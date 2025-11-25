// Package cpuid provides information about the CPU running the current program.
package cpuid

// CPUCacheInfo Stores information about the CPU cache
type CPUCacheInfo struct {
	Level            uint32
	Type             string
	SizeKB           uint32
	Ways             uint32
	LineSizeBytes    uint32
	TotalSets        uint32
	MaxCoresSharing  uint32
	Flags            uint32
	SelfInitializing bool
	FullyAssociative bool
	MaxProcessorIDs  uint32
	WritePolicy      string
}

// ProcessorModel Stores the Processor Model Information
type ProcessorModel struct {
	SteppingID       uint32
	ModelID          uint32
	FamilyID         uint32
	ProcessorType    uint32
	ExtendedModelID  uint32
	ExtendedFamilyID uint32
	ExtendedModel    uint32
	ExtendedFamily   uint32
}

// ProcessorInfo Stores Basic Information about the CPU
type ProcessorInfo struct {
	MaxLogicalProcessors uint32
	InitialAPICID        uint32
	PhysicalAddressBits  uint32
	LinearAddressBits    uint32
	CoreCount            uint32
	ThreadPerCore        uint32
}

// TLBEntry represents a single TLB entry configuration
type TLBEntry struct {
	PageSize      string
	Entries       int
	Associativity string
}

// TLBLevel represents TLB information for a specific cache level
type TLBLevel struct {
	Data        []TLBEntry
	Instruction []TLBEntry
	Unified     []TLBEntry
}

// TLBInfo represents the complete TLB information for a processor
type TLBInfo struct {
	Vendor string
	L1     TLBLevel
	L2     TLBLevel
	L3     TLBLevel
}

// IntelHybridInfo holds hybrid CPU information.
type IntelHybridInfo struct {
	HybridCPU     bool
	NativeModelID uint32
	CoreType      uint32
	CoreTypeName  string
}

// Entry represents one cpuid call result.
type Entry struct {
	Leaf    uint32 `json:"leaf"`
	Subleaf uint32 `json:"subleaf"`
	EAX     uint32 `json:"eax"`
	EBX     uint32 `json:"ebx"`
	ECX     uint32 `json:"ecx"`
	EDX     uint32 `json:"edx"`
}

// Data holds a slice of Entry.
type Data struct {
	Entries []Entry `json:"entries"`
}
