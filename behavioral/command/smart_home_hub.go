package command

import "fmt"

type Command interface {
	Execute() error
	Undo() error
}

type SmartLight struct {
	isTurnedOn bool
	brightness int32
}

func (s *SmartLight) TurnOn() {
	if s.isTurnedOn {
		fmt.Println("The light is already turned on")
		return
	}
	s.isTurnedOn = true
	fmt.Println("The light is turned on")
}

func (s *SmartLight) TurnOff() {
	if !s.isTurnedOn {
		fmt.Println("The light is already off")
		return
	}
	s.isTurnedOn = false
	fmt.Println("The light is turned off")
}

func (s *SmartLight) SetBrightness(level int32) error {
	if level < 0 || level > 100 {
		return fmt.Errorf("brightness level must be within 0 - 100, got %d", level)
	}
	s.brightness = level
	fmt.Printf("Set brightness up to %d level\n", level)
	return nil
}

type Thermostat struct {
	temp float64
}

func (t *Thermostat) SetTemperature(temp float64) {
	t.temp = temp
	fmt.Printf("Set thermostat temperature to %.2f°C\n", temp)
}

type SmartBlinds struct {
	isOpened bool
	open     int32
}

func (sm *SmartBlinds) Open() {
	if sm.isOpened {
		fmt.Println("Smart blind is already opened")
		return
	}
	sm.isOpened = true
	fmt.Println("Opened smart blind")
}

func (sm *SmartBlinds) Close() {
	if !sm.isOpened {
		fmt.Println("Smart blind is already closed")
		return
	}
	sm.isOpened = false
	fmt.Println("Closed smart blind")
}

func (sm *SmartBlinds) SetOpenPercentage(open int32) error {
	if open < 0 || open > 100 {
		return fmt.Errorf("open percentage must be within 0 - 100, got %d", open)
	}
	sm.open = open
	sm.isOpened = open > 0
	fmt.Printf("Set smart blind open percentage to %d%%\n", sm.open)
	return nil
}

type Speaker struct {
	isPlaying bool
	playlist  string
	volume    int32
}

func (sp *Speaker) Play(playlist string) {
	if playlist != "" {
		sp.playlist = playlist
	}
	if sp.isPlaying {
		fmt.Printf("Already playing playlist %q\n", sp.playlist)
		return
	}
	sp.isPlaying = true
	fmt.Printf("Playing playlist %q\n", sp.playlist)
}

func (sp *Speaker) Pause() {
	if !sp.isPlaying {
		fmt.Println("The music is already paused")
		return
	}
	sp.isPlaying = false
	fmt.Println("The music is paused")
}

func (sp *Speaker) SetVolume(vol int32) error {
	if vol < 0 || vol > 100 {
		return fmt.Errorf("volume must be within 0 - 100, got %d", vol)
	}
	sp.volume = vol
	fmt.Printf("Set volume up to %d\n", sp.volume)
	return nil
}

// --- Concrete Commands ---

type LightTurnOnCommand struct {
	light     *SmartLight
	prevState bool
}

func NewLightTurnOnCommand(light *SmartLight) *LightTurnOnCommand {
	return &LightTurnOnCommand{light: light}
}

func (c *LightTurnOnCommand) Execute() error {
	c.prevState = c.light.isTurnedOn
	c.light.TurnOn()
	return nil
}

func (c *LightTurnOnCommand) Undo() error {
	if c.prevState {
		c.light.TurnOn()
	} else {
		c.light.TurnOff()
	}
	return nil
}

type LightTurnOffCommand struct {
	light     *SmartLight
	prevState bool
}

func NewLightTurnOffCommand(light *SmartLight) *LightTurnOffCommand {
	return &LightTurnOffCommand{light: light}
}

func (c *LightTurnOffCommand) Execute() error {
	c.prevState = c.light.isTurnedOn
	c.light.TurnOff()
	return nil
}

func (c *LightTurnOffCommand) Undo() error {
	if c.prevState {
		c.light.TurnOn()
	} else {
		c.light.TurnOff()
	}
	return nil
}

type SetLightBrightnessCommand struct {
	light      *SmartLight
	level      int32
	prevLevel  int32
	prevTurned bool
}

func NewSetLightBrightnessCommand(light *SmartLight, level int32) *SetLightBrightnessCommand {
	return &SetLightBrightnessCommand{light: light, level: level}
}

func (c *SetLightBrightnessCommand) Execute() error {
	c.prevLevel = c.light.brightness
	c.prevTurned = c.light.isTurnedOn
	return c.light.SetBrightness(c.level)
}

func (c *SetLightBrightnessCommand) Undo() error {
	if err := c.light.SetBrightness(c.prevLevel); err != nil {
		return err
	}
	if c.prevTurned {
		c.light.TurnOn()
	} else {
		c.light.TurnOff()
	}
	return nil
}

type SetThermostatTempCommand struct {
	thermostat *Thermostat
	targetTemp float64
	prevTemp   float64
}

func NewSetThermostatTempCommand(thermostat *Thermostat, targetTemp float64) *SetThermostatTempCommand {
	return &SetThermostatTempCommand{thermostat: thermostat, targetTemp: targetTemp}
}

func (c *SetThermostatTempCommand) Execute() error {
	c.prevTemp = c.thermostat.temp
	c.thermostat.SetTemperature(c.targetTemp)
	return nil
}

func (c *SetThermostatTempCommand) Undo() error {
	c.thermostat.SetTemperature(c.prevTemp)
	return nil
}

type OpenBlindsCommand struct {
	blinds    *SmartBlinds
	prevState bool
	prevOpen  int32
}

func NewOpenBlindsCommand(blinds *SmartBlinds) *OpenBlindsCommand {
	return &OpenBlindsCommand{blinds: blinds}
}

func (c *OpenBlindsCommand) Execute() error {
	c.prevState = c.blinds.isOpened
	c.prevOpen = c.blinds.open
	c.blinds.Open()
	return nil
}

func (c *OpenBlindsCommand) Undo() error {
	if err := c.blinds.SetOpenPercentage(c.prevOpen); err != nil {
		return err
	}
	if c.prevState {
		c.blinds.Open()
	} else {
		c.blinds.Close()
	}
	return nil
}

type CloseBlindsCommand struct {
	blinds    *SmartBlinds
	prevState bool
	prevOpen  int32
}

func NewCloseBlindsCommand(blinds *SmartBlinds) *CloseBlindsCommand {
	return &CloseBlindsCommand{blinds: blinds}
}

func (c *CloseBlindsCommand) Execute() error {
	c.prevState = c.blinds.isOpened
	c.prevOpen = c.blinds.open
	c.blinds.Close()
	return nil
}

func (c *CloseBlindsCommand) Undo() error {
	if err := c.blinds.SetOpenPercentage(c.prevOpen); err != nil {
		return err
	}
	if c.prevState {
		c.blinds.Open()
	} else {
		c.blinds.Close()
	}
	return nil
}

type SetBlindsPercentageCommand struct {
	blinds    *SmartBlinds
	open      int32
	prevOpen  int32
	prevState bool
}

func NewSetBlindsPercentageCommand(blinds *SmartBlinds, open int32) *SetBlindsPercentageCommand {
	return &SetBlindsPercentageCommand{blinds: blinds, open: open}
}

func (c *SetBlindsPercentageCommand) Execute() error {
	c.prevOpen = c.blinds.open
	c.prevState = c.blinds.isOpened
	return c.blinds.SetOpenPercentage(c.open)
}

func (c *SetBlindsPercentageCommand) Undo() error {
	if err := c.blinds.SetOpenPercentage(c.prevOpen); err != nil {
		return err
	}
	if c.prevState {
		c.blinds.Open()
	} else {
		c.blinds.Close()
	}
	return nil
}

type PlaySpeakerCommand struct {
	speaker      *Speaker
	playlist     string
	prevPlaying  bool
	prevPlaylist string
}

func NewPlaySpeakerCommand(speaker *Speaker, playlist string) *PlaySpeakerCommand {
	return &PlaySpeakerCommand{speaker: speaker, playlist: playlist}
}

func (c *PlaySpeakerCommand) Execute() error {
	c.prevPlaying = c.speaker.isPlaying
	c.prevPlaylist = c.speaker.playlist
	c.speaker.Play(c.playlist)
	return nil
}

func (c *PlaySpeakerCommand) Undo() error {
	if c.prevPlaying {
		c.speaker.Play(c.prevPlaylist)
	} else {
		c.speaker.Pause()
	}
	return nil
}

type PauseSpeakerCommand struct {
	speaker      *Speaker
	prevPlaying  bool
	prevPlaylist string
}

func NewPauseSpeakerCommand(speaker *Speaker) *PauseSpeakerCommand {
	return &PauseSpeakerCommand{speaker: speaker}
}

func (c *PauseSpeakerCommand) Execute() error {
	c.prevPlaying = c.speaker.isPlaying
	c.prevPlaylist = c.speaker.playlist
	c.speaker.Pause()
	return nil
}

func (c *PauseSpeakerCommand) Undo() error {
	if c.prevPlaying {
		c.speaker.Play(c.prevPlaylist)
	} else {
		c.speaker.Pause()
	}
	return nil
}

type SetSpeakerVolumeCommand struct {
	speaker    *Speaker
	volume     int32
	prevVolume int32
}

func NewSetSpeakerVolumeCommand(speaker *Speaker, volume int32) *SetSpeakerVolumeCommand {
	return &SetSpeakerVolumeCommand{speaker: speaker, volume: volume}
}

func (c *SetSpeakerVolumeCommand) Execute() error {
	c.prevVolume = c.speaker.volume
	return c.speaker.SetVolume(c.volume)
}

func (c *SetSpeakerVolumeCommand) Undo() error {
	return c.speaker.SetVolume(c.prevVolume)
}

type SceneCommand struct {
	name     string
	commands []Command
}

func NewSceneCommand(name string, commands ...Command) *SceneCommand {
	copied := make([]Command, len(commands))
	copy(copied, commands)
	return &SceneCommand{name: name, commands: copied}
}

func (sc *SceneCommand) AddCommand(cmd Command) {
	sc.commands = append(sc.commands, cmd)
}

func (sc *SceneCommand) Execute() error {
	fmt.Printf("--- Executing Scene: %s ---\n", sc.name)
	for i, cmd := range sc.commands {
		if err := cmd.Execute(); err != nil {
			for j := i - 1; j >= 0; j-- {
				_ = sc.commands[j].Undo()
			}
			return fmt.Errorf("scene %q failed at step %d: %w", sc.name, i+1, err)
		}
	}
	return nil
}

func (sc *SceneCommand) Undo() error {
	fmt.Printf("--- Undoing Scene: %s ---\n", sc.name)
	for i := len(sc.commands) - 1; i >= 0; i-- {
		if err := sc.commands[i].Undo(); err != nil {
			return fmt.Errorf("undoing scene %q failed at step %d: %w", sc.name, i+1, err)
		}
	}
	return nil
}

type Executor struct {
	undoStack []Command
	redoStack []Command
	queue     []Command
	scenes    map[string]*SceneCommand
}

func NewExecutor() *Executor {
	return &Executor{
		scenes: make(map[string]*SceneCommand),
	}
}

func (e *Executor) RegisterScene(scene *SceneCommand) {
	e.scenes[scene.name] = scene
}

func (e *Executor) ExecuteCommand(cmd Command) error {
	if err := cmd.Execute(); err != nil {
		return err
	}
	e.undoStack = append(e.undoStack, cmd)
	e.redoStack = nil
	return nil
}

func (e *Executor) ExecuteScene(name string) error {
	scene, ok := e.scenes[name]
	if !ok {
		return fmt.Errorf("scene %q not found", name)
	}
	return e.ExecuteCommand(scene)
}

func (e *Executor) Undo() error {
	if len(e.undoStack) == 0 {
		return fmt.Errorf("nothing to undo")
	}
	lastIdx := len(e.undoStack) - 1
	cmd := e.undoStack[lastIdx]
	e.undoStack = e.undoStack[:lastIdx]

	if err := cmd.Undo(); err != nil {
		return err
	}
	e.redoStack = append(e.redoStack, cmd)
	return nil
}

func (e *Executor) Redo() error {
	if len(e.redoStack) == 0 {
		return fmt.Errorf("nothing to redo")
	}
	lastIdx := len(e.redoStack) - 1
	cmd := e.redoStack[lastIdx]
	e.redoStack = e.redoStack[:lastIdx]

	if err := cmd.Execute(); err != nil {
		return err
	}
	e.undoStack = append(e.undoStack, cmd)
	return nil
}

func (e *Executor) Enqueue(cmd Command) {
	e.queue = append(e.queue, cmd)
}

func (e *Executor) PendingActions() []Command {
	out := make([]Command, len(e.queue))
	copy(out, e.queue)
	return out
}

func (e *Executor) ClearQueue() {
	e.queue = nil
}

func (e *Executor) ExecuteBatch() error {
	for _, cmd := range e.queue {
		if err := e.ExecuteCommand(cmd); err != nil {
			return err
		}
	}
	e.queue = nil
	return nil
}
