package ac

// Assetto Corsa communication structs
// reference to https://docs.assetto.cn/en/networking/udp-remote-telemetry.html
// which is abstracted from official Kunos Simulazioni documentation https://docs.google.com/document/d/1KfkZiIluXZ6mMhLWfDX1qAGbvhGRC3ZUzjVIt5FQpp4/pub

// for int operationId
const (
	opHandshake       int32 = 0
	opSubscribeUpdate int32 = 1
	opDismiss         int32 = 2
)

type handshaker struct {
	Identifier  int32
	Version     int32
	OperationID int32
}

// rtCarInfo received when client has SUBSCRIBE_UPDATE identifier
type rtCarInfo struct {
	Identifier       byte
	_                [3]byte // skip C++ padding in Identifier char
	Size             int32
	SpeedKmh         float32
	SpeedMph         float32
	SpeedMs          float32
	IsAbsEnabled     bool
	IsAbsInAction    bool
	IsTcInAction     bool
	IsTcEnabled      bool
	IsInPit          bool
	IsEngineLimiter  bool
	_                [2]byte // skip C++ padding before AccGVertical
	AccGVertical     float32
	AccGHorizontal   float32
	AccGFrontal      float32
	LapTime          int32
	LastLap          int32
	BestLap          int32
	LapCount         int32
	Gas              float32
	Brake            float32
	Clutch           float32
	EngineRPM        float32
	Steer            float32
	Gear             int32
	CgHeight         float32
	WheelAngularSpd  [4]float32
	SlipAngle        [4]float32
	SlipAngleCP      [4]float32
	SlipRatio        [4]float32
	TyreSlip         [4]float32
	NdSlip           [4]float32
	Load             [4]float32
	Dy               [4]float32
	Mz               [4]float32
	TyreDirtyLevel   [4]float32
	CamberRAD        [4]float32
	TyreRadius       [4]float32
	TyreLoadedRadius [4]float32
	SuspensionHeight [4]float32
	CarPosNormalized float32
	CarSlope         float32
	CarCoordinates   [3]float32
}
