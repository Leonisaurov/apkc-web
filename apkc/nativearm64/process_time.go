package nativearm64

import (
	"encoding/binary"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

func androidGuestTimeOverrides() []ProcessImportOverride {
	return []ProcessImportOverride{
		{Library: "libc.so", Name: "time", Version: "LIBC", Function: guestTime},
		{Library: "libc.so", Name: "localtime_r", Version: "LIBC", Function: guestLocaltimeR},
		{Library: "libc.so", Name: "strftime", Version: "LIBC", Function: guestStrftime},
	}
}

func guestTime(cpu *CPU, _ []string) error {
	seconds := int64(virtualProcessEpochSeconds + cpu.Steps/1_000_000)
	if cpu.X[0] != 0 {
		if err := cpu.Memory.WriteUint(cpu.X[0], 8, uint64(seconds)); err != nil {
			cpu.X[0] = ^uint64(0) // (time_t)-1
			return nil
		}
	}
	cpu.X[0] = uint64(seconds)
	return nil
}

func guestLocaltimeR(cpu *CPU, environment []string) error {
	seconds, err := cpu.Memory.ReadUint(cpu.X[0], 8)
	if err != nil {
		cpu.X[0] = 0
		return nil
	}
	location := guestProcessLocation(environment)
	local := time.Unix(int64(seconds), 0).In(location)
	_, offset := local.Zone()
	zone, _ := local.Zone()
	var tm [56]byte // Android AArch64 struct tm, including tm_gmtoff and tm_zone.
	binary.LittleEndian.PutUint32(tm[0:], uint32(int32(local.Second())))
	binary.LittleEndian.PutUint32(tm[4:], uint32(int32(local.Minute())))
	binary.LittleEndian.PutUint32(tm[8:], uint32(int32(local.Hour())))
	binary.LittleEndian.PutUint32(tm[12:], uint32(int32(local.Day())))
	binary.LittleEndian.PutUint32(tm[16:], uint32(int32(local.Month()-1)))
	binary.LittleEndian.PutUint32(tm[20:], uint32(int32(local.Year()-1900)))
	binary.LittleEndian.PutUint32(tm[24:], uint32(int32(local.Weekday())))
	binary.LittleEndian.PutUint32(tm[28:], uint32(int32(local.YearDay()-1)))
	if local.IsDST() {
		binary.LittleEndian.PutUint32(tm[32:], 1)
	}
	binary.LittleEndian.PutUint64(tm[40:], uint64(int64(offset)))
	binary.LittleEndian.PutUint64(tm[48:], processOverrideDataBase)
	if err := cpu.Memory.Write(cpu.X[1], tm[:]); err != nil {
		cpu.X[0] = 0
		return nil
	}
	zoneBytes := []byte(zone)
	if len(zoneBytes) >= 64 {
		zoneBytes = zoneBytes[:63]
	}
	zoneBytes = append(zoneBytes, 0)
	if err := cpu.Memory.Write(processOverrideDataBase, zoneBytes); err != nil {
		cpu.X[0] = 0
		return nil
	}
	cpu.X[0] = cpu.X[1]
	return nil
}

func guestStrftime(cpu *CPU, _ []string) error {
	buffer, capacity := cpu.X[0], cpu.X[1]
	if capacity == 0 || capacity > processMaxStringBytes {
		cpu.X[0] = 0
		return nil
	}
	format, err := readGuestCString(cpu.Memory, cpu.X[2], processMaxStringBytes)
	if err != nil {
		cpu.X[0] = 0
		return nil
	}
	var tm [56]byte
	if err := cpu.Memory.Read(cpu.X[3], tm[:]); err != nil {
		cpu.X[0] = 0
		return nil
	}
	readInt := func(offset int) int {
		return int(int32(binary.LittleEndian.Uint32(tm[offset:])))
	}
	zonePointer := binary.LittleEndian.Uint64(tm[48:])
	zone := "UTC"
	if zonePointer != 0 {
		if value, readErr := readGuestCString(cpu.Memory, zonePointer, 64); readErr == nil && value != "" {
			zone = value
		}
	}
	seconds := int64(readInt(0))
	minute, hour, day := readInt(4), readInt(8), readInt(12)
	month, year := time.Month(readInt(16)+1), readInt(20)+1900
	weekday := time.Weekday(readInt(24))
	dayOfYear := readInt(28) + 1
	daylight := readInt(32) != 0
	zoneOffset := int(int64(binary.LittleEndian.Uint64(tm[40:])))
	location := time.FixedZone(zone, zoneOffset)
	value := time.Date(year, month, day, hour, minute, int(seconds), 0, location)
	formatted := formatGuestStrftime(format, value, zone, daylight, weekday, dayOfYear)
	if uint64(len(formatted))+1 > capacity {
		cpu.X[0] = 0
		return nil
	}
	output := append(append([]byte(nil), formatted...), 0)
	if err := cpu.Memory.Write(buffer, output); err != nil {
		cpu.X[0] = 0
		return nil
	}
	cpu.X[0] = uint64(len(formatted))
	return nil
}

func guestProcessLocation(environment []string) *time.Location {
	timezone := ""
	for _, entry := range environment {
		key, value, found := strings.Cut(entry, "=")
		if found && key == "TZ" {
			timezone = strings.TrimPrefix(value, ":")
			break
		}
	}
	switch timezone {
	case "", "UTC", "UTC0", "GMT", "GMT0", "Etc/UTC":
		return time.UTC
	}
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.UTC
	}
	return location
}

func formatGuestStrftime(format string, value time.Time, zone string, daylight bool,
	weekday time.Weekday, dayOfYear int) string {
	var output strings.Builder
	output.Grow(len(format) + 32)
	for index := 0; index < len(format); index++ {
		if format[index] != '%' || index+1 >= len(format) {
			output.WriteByte(format[index])
			continue
		}
		index++
		switch format[index] {
		case '%':
			output.WriteByte('%')
		case 'a':
			output.WriteString(value.Format("Mon"))
		case 'A':
			output.WriteString(value.Format("Monday"))
		case 'b', 'h':
			output.WriteString(value.Format("Jan"))
		case 'B':
			output.WriteString(value.Format("January"))
		case 'c':
			output.WriteString(value.Format("Mon Jan _2 15:04:05 2006"))
		case 'C':
			output.WriteString(fmt.Sprintf("%02d", value.Year()/100))
		case 'd':
			output.WriteString(value.Format("02"))
		case 'D':
			output.WriteString(value.Format("01/02/06"))
		case 'e':
			output.WriteString(fmt.Sprintf("%2d", value.Day()))
		case 'F':
			output.WriteString(value.Format("2006-01-02"))
		case 'H':
			output.WriteString(value.Format("15"))
		case 'I':
			output.WriteString(value.Format("03"))
		case 'j':
			output.WriteString(fmt.Sprintf("%03d", dayOfYear))
		case 'm':
			output.WriteString(value.Format("01"))
		case 'M':
			output.WriteString(value.Format("04"))
		case 'n':
			output.WriteByte('\n')
		case 'p':
			if value.Hour() < 12 {
				output.WriteString("AM")
			} else {
				output.WriteString("PM")
			}
		case 'P':
			output.WriteString(value.Format("pm"))
		case 'r':
			output.WriteString(value.Format("03:04:05 PM"))
		case 'R':
			output.WriteString(value.Format("15:04"))
		case 'S':
			output.WriteString(value.Format("05"))
		case 't':
			output.WriteByte('\t')
		case 'T':
			output.WriteString(value.Format("15:04:05"))
		case 'u':
			number := int(weekday)
			if number == 0 {
				number = 7
			}
			output.WriteByte(byte('0' + number))
		case 'w':
			output.WriteByte(byte('0' + int(weekday)))
		case 'x':
			output.WriteString(value.Format("01/02/06"))
		case 'X':
			output.WriteString(value.Format("15:04:05"))
		case 'y':
			output.WriteString(value.Format("06"))
		case 'Y':
			output.WriteString(value.Format("2006"))
		case 'z':
			output.WriteString(value.Format("-0700"))
		case 'Z':
			output.WriteString(zone)
		default:
			output.WriteByte('%')
			output.WriteByte(format[index])
		}
	}
	_ = daylight
	return output.String()
}
