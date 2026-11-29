package command

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type Cmd interface {
	Name() string
	Execute() error
	Rollback() error
}

type VolumeService struct {
	volumes map[string]string
}

func NewVolumeService() *VolumeService {
	return &VolumeService{
		volumes: make(map[string]string),
	}
}

func (v *VolumeService) CreateVolume(volume string) (string, error) {
	if volume == "" {
		return "", errors.New("volume spec cannot be empty")
	}
	id := uuid.New().String()
	v.volumes[id] = volume
	return id, nil
}

func (v *VolumeService) ReleaseVolume(id string) error {
	if _, ok := v.volumes[id]; !ok {
		return fmt.Errorf("volume id %q not found", id)
	}
	delete(v.volumes, id)
	return nil
}

type DNSService struct {
	records map[string]string
}

func NewDNSService() *DNSService {
	return &DNSService{
		records: make(map[string]string),
	}
}

func (d *DNSService) CreateRecord(hostname, ip string) error {
	if hostname == "" || ip == "" {
		return errors.New("hostname and ip are required")
	}
	d.records[hostname] = ip
	return nil
}

func (d *DNSService) RemoveRecord(hostname string) error {
	if _, ok := d.records[hostname]; !ok {
		return fmt.Errorf("dns record %q not found", hostname)
	}
	delete(d.records, hostname)
	return nil
}

type FirewallService struct {
	tcpPorts map[string]struct{}
}

func NewFirewallService() *FirewallService {
	return &FirewallService{
		tcpPorts: make(map[string]struct{}),
	}
}

func (f *FirewallService) OpenPort(host string) error {
	if host == "" {
		return errors.New("host cannot be empty")
	}
	f.tcpPorts[host] = struct{}{}
	return nil
}

func (f *FirewallService) ClosePort(host string) error {
	if _, ok := f.tcpPorts[host]; !ok {
		return fmt.Errorf("firewall rule for host %q not found", host)
	}
	delete(f.tcpPorts, host)
	return nil
}

type CreateVolumeCommand struct {
	service *VolumeService
	volume  string
	id      string
}

func NewCreateVolumeCommand(service *VolumeService, volume string) *CreateVolumeCommand {
	return &CreateVolumeCommand{
		service: service,
		volume:  volume,
	}
}

func (c *CreateVolumeCommand) Name() string {
	return fmt.Sprintf("CreateVolume(%s)", c.volume)
}

func (c *CreateVolumeCommand) Execute() error {
	id, err := c.service.CreateVolume(c.volume)
	if err != nil {
		return err
	}
	c.id = id
	return nil
}

func (c *CreateVolumeCommand) Rollback() error {
	if c.id == "" {
		return nil
	}
	err := c.service.ReleaseVolume(c.id)
	if err != nil {
		return err
	}
	c.id = ""
	return nil
}

type CreateDNSRecordCommand struct {
	service  *DNSService
	hostname string
	ip       string
	created  bool
}

func NewCreateDNSRecordCommand(service *DNSService, hostname, ip string) *CreateDNSRecordCommand {
	return &CreateDNSRecordCommand{
		service:  service,
		hostname: hostname,
		ip:       ip,
	}
}

func (c *CreateDNSRecordCommand) Name() string {
	return fmt.Sprintf("CreateDNSRecord(%s -> %s)", c.hostname, c.ip)
}

func (c *CreateDNSRecordCommand) Execute() error {
	if err := c.service.CreateRecord(c.hostname, c.ip); err != nil {
		return err
	}
	c.created = true
	return nil
}

func (c *CreateDNSRecordCommand) Rollback() error {
	if !c.created {
		return nil
	}
	if err := c.service.RemoveRecord(c.hostname); err != nil {
		return err
	}
	c.created = false
	return nil
}

type OpenFirewallPortCommand struct {
	service *FirewallService
	host    string
	opened  bool
}

func NewOpenFirewallPortCommand(service *FirewallService, host string) *OpenFirewallPortCommand {
	return &OpenFirewallPortCommand{
		service: service,
		host:    host,
	}
}

func (c *OpenFirewallPortCommand) Name() string {
	return fmt.Sprintf("OpenFirewallPort(%s)", c.host)
}

func (c *OpenFirewallPortCommand) Execute() error {
	if err := c.service.OpenPort(c.host); err != nil {
		return err
	}
	c.opened = true
	return nil
}

func (c *OpenFirewallPortCommand) Rollback() error {
	if !c.opened {
		return nil
	}
	if err := c.service.ClosePort(c.host); err != nil {
		return err
	}
	c.opened = false
	return nil
}

type Status string

const (
	StatusSucceeded      Status = "SUCCEEDED"
	StatusFailed         Status = "FAILED"
	StatusRolledBack     Status = "ROLLED_BACK"
	StatusRollbackFailed Status = "ROLLBACK_FAILED"
)

type AuditEntry struct {
	CommandName string
	Attempts    int
	Status      Status
	Error       string
}

type JobRunner struct {
	maxRetries int
	queue      []Cmd
	completed  []Cmd
	auditLog   []AuditEntry
}

func NewJobRunner(maxRetries int) *JobRunner {
	if maxRetries < 1 {
		maxRetries = 1
	}
	return &JobRunner{
		maxRetries: maxRetries,
	}
}

func (r *JobRunner) Enqueue(cmd Cmd) {
	r.queue = append(r.queue, cmd)
}

func (r *JobRunner) RunNext() error {
	if len(r.queue) == 0 {
		return nil
	}
	cmd := r.queue[0]
	r.queue = r.queue[1:]
	return r.executeWithRetry(cmd)
}

func (r *JobRunner) RunAll() error {
	for len(r.queue) > 0 {
		cmd := r.queue[0]
		r.queue = r.queue[1:]
		if err := r.executeWithRetry(cmd); err != nil {
			rollbackErrs := r.rollbackCompleted()
			if len(rollbackErrs) > 0 {
				return fmt.Errorf("execution failed (%w) with rollback errors: %v", err, rollbackErrs)
			}
			return err
		}
	}
	return nil
}

func (r *JobRunner) executeWithRetry(cmd Cmd) error {
	var lastErr error
	attempts := 0

	for attempts < r.maxRetries {
		attempts++
		if err := cmd.Execute(); err != nil {
			lastErr = err
			continue
		}

		r.completed = append(r.completed, cmd)
		r.auditLog = append(r.auditLog, AuditEntry{
			CommandName: cmd.Name(),
			Attempts:    attempts,
			Status:      StatusSucceeded,
		})
		return nil
	}

	r.auditLog = append(r.auditLog, AuditEntry{
		CommandName: cmd.Name(),
		Attempts:    attempts,
		Status:      StatusFailed,
		Error:       lastErr.Error(),
	})
	return lastErr
}

func (r *JobRunner) rollbackCompleted() []error {
	var rollbackErrs []error

	for i := len(r.completed) - 1; i >= 0; i-- {
		cmd := r.completed[i]
		if err := cmd.Rollback(); err != nil {
			rollbackErrs = append(rollbackErrs, err)
			r.updateAuditStatus(cmd.Name(), StatusRollbackFailed, err.Error())
			continue
		}
		r.updateAuditStatus(cmd.Name(), StatusRolledBack, "")
	}

	r.completed = nil
	return rollbackErrs
}

func (r *JobRunner) updateAuditStatus(name string, status Status, errMsg string) {
	for i := len(r.auditLog) - 1; i >= 0; i-- {
		if r.auditLog[i].CommandName == name && r.auditLog[i].Status == StatusSucceeded {
			r.auditLog[i].Status = status
			r.auditLog[i].Error = errMsg
			return
		}
	}
}

func (r *JobRunner) AuditLog() []AuditEntry {
	out := make([]AuditEntry, len(r.auditLog))
	copy(out, r.auditLog)
	return out
}
