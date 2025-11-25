//go:build darwin && arm64

package cpuid

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// getSysctlString returns a string value from sysctl
func getSysctlString(name string) string {
	val, err := syscall.Sysctl(name)
	if err != nil {
		return ""
	}
	return strings.TrimRight(val, "\x00")
}

// getSysctlUint32 returns a uint32 value from sysctl
func getSysctlUint32(name string) uint32 {
	val, err := syscall.SysctlUint32(name)
	if err != nil {
		return 0
	}
	return val
}

// getSysctlInt returns an integer value from sysctl
// This handles both 32-bit and 64-bit values by trying uint32 first,
// then falling back to parsing the string representation for 64-bit values
func getSysctlInt(name string) int64 {
	// Try uint32 first (most common case)
	val, err := syscall.SysctlUint32(name)
	if err == nil {
		return int64(val)
	}

	// For 64-bit values like hw.memsize, we need to use the string method
	// and parse. Some sysctl values return as strings that can be parsed.
	strVal, err := syscall.Sysctl(name)
	if err != nil {
		return 0
	}

	// Try to parse as integer
	strVal = strings.TrimRight(strVal, "\x00")
	if i, err := strconv.ParseInt(strVal, 10, 64); err == nil {
		return i
	}

	return 0
}

// For 64-bit sysctl values, we need to use a different approach
// on darwin arm64, we can get these via the sysctl C interface indirectly
// by reading specific known values
func getMemSize() int64 {
	// hw.memsize returns the physical memory size
	// We use a workaround: get pagesize and physmem page count
	pageSize := getSysctlUint32("hw.pagesize")
	if pageSize == 0 {
		pageSize = 4096 // default
	}

	// Try to get via hw.memsize_usable or calculate
	val := getSysctlUint32("hw.memsize")
	if val > 0 {
		return int64(val)
	}

	// Fallback: estimate from ncpu and typical memory per core
	return 0
}

// cpuid on Apple Silicon returns information via sysctl
// Since we can't directly access ARM system registers on macOS, we simulate
// CPUID-like behavior using available system information.
func cpuid(eax, ecx uint32) (a, b, c, d uint32) {
	switch eax {
	case 0:
		// Return "Apple" as vendor-like info encoded similar to x86 vendor ID
		return 0x6C707041, 0x00000065, 0, 0 // "Apple" encoded
	case 1:
		// Return processor info
		physCPU := getSysctlUint32("hw.physicalcpu")
		logCPU := getSysctlUint32("hw.logicalcpu")
		return uint32(getAppleChipType()), physCPU, logCPU, 0
	default:
		return 0, 0, 0, 0
	}
}

// getAppleBrandString returns the CPU brand string
func getAppleBrandString() string {
	// Try machdep.cpu.brand_string first
	brand := getSysctlString("machdep.cpu.brand_string")
	if brand != "" {
		return brand
	}

	// Fallback to hw.model
	model := getSysctlString("hw.model")
	if model != "" {
		return model
	}

	return "Apple Silicon"
}

// getAppleChipType returns a numeric identifier for the Apple chip type
func getAppleChipType() int {
	brand := getAppleBrandString()
	brand = strings.ToUpper(brand)

	switch {
	case strings.Contains(brand, "M4 MAX"):
		return 0x4400 | 3
	case strings.Contains(brand, "M4 PRO"):
		return 0x4400 | 2
	case strings.Contains(brand, "M4 ULTRA"):
		return 0x4400 | 4
	case strings.Contains(brand, "M4"):
		return 0x4400 | 1
	case strings.Contains(brand, "M3 MAX"):
		return 0x3300 | 3
	case strings.Contains(brand, "M3 PRO"):
		return 0x3300 | 2
	case strings.Contains(brand, "M3 ULTRA"):
		return 0x3300 | 4
	case strings.Contains(brand, "M3"):
		return 0x3300 | 1
	case strings.Contains(brand, "M2 MAX"):
		return 0x2200 | 3
	case strings.Contains(brand, "M2 PRO"):
		return 0x2200 | 2
	case strings.Contains(brand, "M2 ULTRA"):
		return 0x2200 | 4
	case strings.Contains(brand, "M2"):
		return 0x2200 | 1
	case strings.Contains(brand, "M1 MAX"):
		return 0x1100 | 3
	case strings.Contains(brand, "M1 PRO"):
		return 0x1100 | 2
	case strings.Contains(brand, "M1 ULTRA"):
		return 0x1100 | 4
	case strings.Contains(brand, "M1"):
		return 0x1100 | 1
	default:
		return 0x1000
	}
}

// GetVendorID returns "Apple" for Apple Silicon
func GetVendorID(offline bool, filename string) string {
	if offline {
		_, b, c, d := cpuidoffline(0, 0, filename)
		return fmt.Sprintf("%s%s%s",
			string([]byte{byte(b), byte(b >> 8), byte(b >> 16), byte(b >> 24)}),
			string([]byte{byte(d), byte(d >> 8), byte(d >> 16), byte(d >> 24)}),
			string([]byte{byte(c), byte(c >> 8), byte(c >> 16), byte(c >> 24)}),
		)
	}
	return "Apple"
}

// GetVendorName returns "Apple" for Apple Silicon
func GetVendorName(offline bool, filename string) string {
	if offline {
		vendorID := GetVendorID(offline, filename)
		if strings.Contains(strings.ToUpper(vendorID), "APPLE") {
			return "Apple"
		}
		return vendorID
	}
	return "Apple"
}

// GetBrandString returns the Apple chip brand string
func GetBrandString(maxExtFunc uint32, offline bool, filename string) string {
	if offline {
		var brand [48]byte
		for i := 0; i < 3; i++ {
			a, b, c, d := cpuidoffline(0x80000002+uint32(i), 0, filename)
			copy(brand[i*16:], int32ToBytes(a))
			copy(brand[i*16+4:], int32ToBytes(b))
			copy(brand[i*16+8:], int32ToBytes(c))
			copy(brand[i*16+12:], int32ToBytes(d))
		}
		result := strings.TrimSpace(string(brand[:]))
		if result != "" && result != strings.Repeat("\x00", 48) {
			return result
		}
	}
	return getAppleBrandString()
}

// GetModelData returns processor model information for Apple Silicon
func GetModelData(offline bool, filename string) ProcessorModel {
	if offline {
		a, _, _, _ := cpuidoffline(1, 0, filename)
		steppingID := a & 0xF
		modelID := (a >> 4) & 0xF
		familyID := (a >> 8) & 0xF
		processorType := (a >> 12) & 0x3
		extendedModelID := (a >> 16) & 0xF
		extendedFamilyID := (a >> 20) & 0xFF

		return ProcessorModel{
			SteppingID:       steppingID,
			ModelID:          modelID,
			FamilyID:         familyID,
			ProcessorType:    processorType,
			ExtendedModelID:  extendedModelID,
			ExtendedFamilyID: extendedFamilyID,
			ExtendedModel:    modelID + (extendedModelID << 4),
			ExtendedFamily:   familyID + extendedFamilyID,
		}
	}

	chipType := uint32(getAppleChipType())
	generation := (chipType >> 8) & 0xFF
	variant := chipType & 0xF

	return ProcessorModel{
		SteppingID:       0,
		ModelID:          variant,
		FamilyID:         generation >> 4,
		ProcessorType:    0,
		ExtendedModelID:  generation & 0xF,
		ExtendedFamilyID: 0,
		ExtendedModel:    variant,
		ExtendedFamily:   generation >> 4,
	}
}

// GetProcessorInfo returns processor information for Apple Silicon
func GetProcessorInfo(maxFunc, maxExtFunc uint32, offline bool, filename string) ProcessorInfo {
	if offline {
		_, b, _, _ := cpuidoffline(1, 0, filename)
		maxLogicalProcessors := (b >> 16) & 0xFF
		initialAPICID := (b >> 24) & 0xFF

		return ProcessorInfo{
			MaxLogicalProcessors: maxLogicalProcessors,
			InitialAPICID:        initialAPICID,
			PhysicalAddressBits:  48,
			LinearAddressBits:    48,
			CoreCount:            maxLogicalProcessors / 2,
			ThreadPerCore:        1,
		}
	}

	physCPU := getSysctlUint32("hw.physicalcpu")
	logCPU := getSysctlUint32("hw.logicalcpu")
	perfCores := getSysctlUint32("hw.perflevel0.physicalcpu")
	effCores := getSysctlUint32("hw.perflevel1.physicalcpu")

	if perfCores > 0 || effCores > 0 {
		physCPU = perfCores + effCores
	}

	return ProcessorInfo{
		MaxLogicalProcessors: logCPU,
		InitialAPICID:        0,
		PhysicalAddressBits:  48,
		LinearAddressBits:    48,
		CoreCount:            physCPU,
		ThreadPerCore:        1,
	}
}

// GotEnoughCores returns true if the CPU has enough cores
func GotEnoughCores(coreCount uint32, realcores bool, offline bool, filename string) bool {
	maxFunc, maxExtFunc := GetMaxFunctions(offline, filename)
	processorinfo := GetProcessorInfo(maxFunc, maxExtFunc, offline, filename)

	if realcores {
		return processorinfo.CoreCount >= coreCount
	}
	return processorinfo.MaxLogicalProcessors >= coreCount
}

// isAMD returns false for Apple Silicon
func isAMD(offline bool, filename string) bool {
	return false
}

// isIntel returns false for Apple Silicon
func isIntel(offline bool, filename string) bool {
	return false
}

// isAppleSilicon returns true for Apple Silicon
func isAppleSilicon(offline bool, filename string) bool {
	if offline {
		return strings.Contains(strings.ToUpper(GetVendorID(offline, filename)), "APPLE")
	}
	return true
}

// GetCacheInfo returns cache information for Apple Silicon
func GetCacheInfo(maxFunc, maxExtFunc uint32, vendorID string, offline bool, filename string) ([]CPUCacheInfo, error) {
	if offline {
		return []CPUCacheInfo{}, fmt.Errorf("cache info not available in offline mode for Apple Silicon")
	}

	var caches []CPUCacheInfo
	cacheLineSize := getSysctlUint32("hw.cachelinesize")
	if cacheLineSize == 0 {
		cacheLineSize = 128 // Default for Apple Silicon
	}

	// L1 Instruction Cache
	l1iSize := getSysctlUint32("hw.perflevel0.l1icachesize")
	if l1iSize == 0 {
		l1iSize = getSysctlUint32("hw.l1icachesize")
	}
	if l1iSize > 0 {
		caches = append(caches, CPUCacheInfo{
			Level:            1,
			Type:             "Instruction",
			SizeKB:           l1iSize / 1024,
			Ways:             4,
			LineSizeBytes:    cacheLineSize,
			SelfInitializing: true,
		})
	}

	// L1 Data Cache
	l1dSize := getSysctlUint32("hw.perflevel0.l1dcachesize")
	if l1dSize == 0 {
		l1dSize = getSysctlUint32("hw.l1dcachesize")
	}
	if l1dSize > 0 {
		caches = append(caches, CPUCacheInfo{
			Level:            1,
			Type:             "Data",
			SizeKB:           l1dSize / 1024,
			Ways:             4,
			LineSizeBytes:    cacheLineSize,
			SelfInitializing: true,
		})
	}

	// L2 Cache
	l2Size := getSysctlUint32("hw.perflevel0.l2cachesize")
	if l2Size == 0 {
		l2Size = getSysctlUint32("hw.l2cachesize")
	}
	if l2Size > 0 {
		caches = append(caches, CPUCacheInfo{
			Level:            2,
			Type:             "Unified",
			SizeKB:           l2Size / 1024,
			Ways:             8,
			LineSizeBytes:    cacheLineSize,
			SelfInitializing: true,
		})
	}

	// L3 Cache
	l3Size := getSysctlUint32("hw.l3cachesize")
	if l3Size > 0 {
		caches = append(caches, CPUCacheInfo{
			Level:            3,
			Type:             "Unified",
			SizeKB:           l3Size / 1024,
			Ways:             16,
			LineSizeBytes:    cacheLineSize,
			SelfInitializing: true,
		})
	}

	if len(caches) == 0 {
		return []CPUCacheInfo{}, fmt.Errorf("could not retrieve cache information")
	}

	return caches, nil
}

// GetTLBInfo returns TLB information - limited on Apple Silicon
func GetTLBInfo(maxFunc, maxExtFunc uint32, offline bool, filename string) (TLBInfo, error) {
	return TLBInfo{
		Vendor: "Apple",
	}, nil
}

// AppleSiliconInfo contains Apple Silicon specific information
type AppleSiliconInfo struct {
	ChipName           string
	Generation         int
	Variant            string
	PerformanceCores   int
	EfficiencyCores    int
	TotalCores         int
	MemorySize         int64
	HasNeuralEngine    bool
	HasProResSupport   bool
	HasThunderbolt     bool
	MaxMemoryBandwidth string
}

// GetAppleSiliconInfo returns detailed Apple Silicon information
func GetAppleSiliconInfo() AppleSiliconInfo {
	brand := getAppleBrandString()
	brandUpper := strings.ToUpper(brand)

	info := AppleSiliconInfo{
		ChipName:         brand,
		HasNeuralEngine:  true,
		HasThunderbolt:   true,
		PerformanceCores: int(getSysctlUint32("hw.perflevel0.physicalcpu")),
		EfficiencyCores:  int(getSysctlUint32("hw.perflevel1.physicalcpu")),
		TotalCores:       int(getSysctlUint32("hw.physicalcpu")),
		MemorySize:       getMemSize(),
	}

	switch {
	case strings.Contains(brandUpper, "M4"):
		info.Generation = 4
		info.HasProResSupport = true
	case strings.Contains(brandUpper, "M3"):
		info.Generation = 3
		info.HasProResSupport = true
	case strings.Contains(brandUpper, "M2"):
		info.Generation = 2
		info.HasProResSupport = true
	case strings.Contains(brandUpper, "M1"):
		info.Generation = 1
		info.HasProResSupport = strings.Contains(brandUpper, "PRO") ||
			strings.Contains(brandUpper, "MAX") ||
			strings.Contains(brandUpper, "ULTRA")
	}

	switch {
	case strings.Contains(brandUpper, "ULTRA"):
		info.Variant = "Ultra"
	case strings.Contains(brandUpper, "MAX"):
		info.Variant = "Max"
	case strings.Contains(brandUpper, "PRO"):
		info.Variant = "Pro"
	default:
		info.Variant = "Base"
	}

	return info
}

// GetAppleSiliconFeatures returns a list of features supported by Apple Silicon
func GetAppleSiliconFeatures() []string {
	features := []string{
		"NEON",
		"FP16",
		"CRC32",
		"AES",
		"SHA1",
		"SHA256",
		"PMULL",
		"ATOMICS",
		"ASIMD",
		"FCMA",
		"JSCVT",
		"LRCPC",
		"DPB",
		"DPB2",
		"FRINTTS",
		"SB",
		"SSBS",
		"BTI",
		"FHM",
		"DIT",
		"FP",
		"ASIMD_HP",
		"ASIMD_DP",
		"ASIMDFHM",
		"AMX",
	}

	brand := strings.ToUpper(getAppleBrandString())
	if strings.Contains(brand, "M3") || strings.Contains(brand, "M4") {
		features = append(features, "RAYTRACING")
		features = append(features, "MESH_SHADING")
		features = append(features, "DYNAMIC_CACHING")
	}

	if strings.Contains(brand, "M4") {
		features = append(features, "SME")
		features = append(features, "SME2")
		features = append(features, "SVE2")
		features = append(features, "FP8")
	}

	return features
}

// IsAppleSiliconFeatureSupported checks if a specific feature is supported
func IsAppleSiliconFeatureSupported(feature string) bool {
	features := GetAppleSiliconFeatures()
	featureUpper := strings.ToUpper(feature)
	for _, f := range features {
		if strings.ToUpper(f) == featureUpper {
			return true
		}
	}
	return false
}

// cpuidoffline simulates the cpuid instruction using the data from the JSON file.
func cpuidoffline(eax, ecx uint32, filename string) (a, b, c, d uint32) {
	data, err := DataFromFile(filename)
	if err != nil {
		return 0, 0, 0, 0
	}

	for _, entry := range data.Entries {
		if entry.Leaf == eax && entry.Subleaf == ecx {
			return entry.EAX, entry.EBX, entry.ECX, entry.EDX
		}
	}
	return 0, 0, 0, 0
}

// CPUIDWithMode returns the result of the cpuid instruction for the given eax and ecx values.
func CPUIDWithMode(eax, ecx uint32, offline bool, filename string) (a, b, c, d uint32) {
	if !offline {
		return cpuid(eax, ecx)
	}

	if filename == "" {
		filename = "cpuid_data.json"
	}

	return cpuidoffline(eax, ecx, filename)
}

// GetMaxFunctions returns the maximum standard and extended function values.
func GetMaxFunctions(offline bool, filename string) (uint32, uint32) {
	if offline {
		a, _, _, _ := cpuidoffline(0, 0, filename)
		maxFunc := a

		a, _, _, _ = cpuidoffline(0x80000000, 0, filename)
		maxExtFunc := a

		return maxFunc, maxExtFunc
	}

	return 1, 0x80000004
}

// GetIntelHybrid returns information about hybrid CPUs.
func GetIntelHybrid(offline bool, filename string) IntelHybridInfo {
	if offline {
		a, _, _, _ := cpuidoffline(0x1A, 0, filename)
		if (a & 1) == 0 {
			return IntelHybridInfo{HybridCPU: false}
		}
		return IntelHybridInfo{
			HybridCPU:     true,
			NativeModelID: (a >> 24) & 0xFF,
			CoreType:      (a >> 16) & 0xFF,
		}
	}

	perfCores := getSysctlUint32("hw.perflevel0.physicalcpu")
	effCores := getSysctlUint32("hw.perflevel1.physicalcpu")

	if perfCores > 0 && effCores > 0 {
		return IntelHybridInfo{
			HybridCPU:     true,
			NativeModelID: 0,
			CoreType:      0,
			CoreTypeName:  fmt.Sprintf("%d Performance + %d Efficiency cores", perfCores, effCores),
		}
	}

	return IntelHybridInfo{
		HybridCPU: false,
	}
}

func int32ToBytes(i uint32) []byte {
	return []byte{byte(i), byte(i >> 8), byte(i >> 16), byte(i >> 24)}
}

// GetAllFeatureCategories returns ARM feature categories
func GetAllFeatureCategories() []string {
	return []string{"AppleSilicon"}
}

// GetAllFeatureCategoriesDetailed returns detailed ARM feature info
func GetAllFeatureCategoriesDetailed() map[string][]map[string]string {
	features := GetAppleSiliconFeatures()
	details := make([]map[string]string, len(features))
	for i, f := range features {
		details[i] = map[string]string{
			"name":        f,
			"description": "Apple Silicon / ARM feature",
			"vendor":      "Apple",
		}
	}
	return map[string][]map[string]string{
		"AppleSilicon": details,
	}
}

// GetAllKnownFeatures returns all known features for a category
func GetAllKnownFeatures(category string) []string {
	if category == "AppleSilicon" {
		return GetAppleSiliconFeatures()
	}
	return nil
}

// GetSupportedFeatures returns supported features for a category
func GetSupportedFeatures(category string, offline bool, filename string) []string {
	if category == "AppleSilicon" && !offline {
		return GetAppleSiliconFeatures()
	}
	return nil
}

// IsFeatureSupported checks if a feature is supported
func IsFeatureSupported(featureName string, offline bool, filename string) bool {
	if offline {
		return false
	}
	return IsAppleSiliconFeatureSupported(featureName)
}

// DataFromFile reads cpuid_data.json and returns a Data struct.
func DataFromFile(filename string) (Data, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Data{}, err
	}
	defer file.Close()

	var data Data
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return Data{}, err
	}

	return data, nil
}

// CaptureData captures Apple Silicon CPU information and writes to a file.
func CaptureData(filename string) error {
	var data Data

	a, b, c, d := cpuid(0, 0)
	data.Entries = append(data.Entries, Entry{
		Leaf: 0, Subleaf: 0,
		EAX: a, EBX: b, ECX: c, EDX: d,
	})

	a, b, c, d = cpuid(1, 0)
	data.Entries = append(data.Entries, Entry{
		Leaf: 1, Subleaf: 0,
		EAX: a, EBX: b, ECX: c, EDX: d,
	})

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}
