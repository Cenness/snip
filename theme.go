package main

import (
	"fmt"
	"math"
	"strings"
)

type ColorRole uint8

const (
	ColorNeutral0 ColorRole = iota
	ColorNeutral5
	ColorNeutral10
	ColorNeutral20
	ColorNeutral30
	ColorNeutral40
	ColorNeutral50
	ColorNeutral60
	ColorNeutral70
	ColorNeutral80
	ColorNeutral90
	ColorNeutral100
	ColorAppBG
	ColorSurfaceMain
	ColorSurfaceElevated
	ColorSurfaceHigher
	ColorSurfaceHighest
	ColorDivider
	ColorDividerLight
	ColorControlBG
	ColorControlBGDisabled
	ColorControlBGHover
	ColorControlBGPressed
	ColorControlBorder
	ColorControlBorderDisabled
	ColorControlBorderHover
	ColorControlBorderFocus
	ColorControlIcon
	ColorControlIconDisabled
	ColorControlPlaceholder
	ColorControlText
	ColorControlTextDisabled
	ColorIcon
	ColorIconActive
	ColorIconDisabled
	ColorIconHover
	ColorTextPrimary
	ColorTextSecondary
	ColorTextTertiary
	ColorTextDisabled
	ColorTextCritical
	ColorPrimary5
	ColorPrimary10
	ColorPrimary20
	ColorPrimary50
	ColorPrimary60
	ColorPrimary70
	ColorPrimaryContrast
	ColorCritical5
	ColorCritical10
	ColorCritical20
	ColorCritical50
	ColorCritical60
	ColorCritical70
	ColorCriticalContrast
	ColorTextOnPrimary
	ColorSelectionDashLight
	ColorSelectionDashDark
	ColorShadow
)

type FontRole uint8

const (
	FontBody FontRole = iota
	FontHeading
	FontButton
)

type FontSpec struct {
	Family string
	Size   int
	Weight int
}

type ShadowLayer struct {
	OffsetX int
	OffsetY int
	Blur    int
	Alpha   uint8
}

// Theme contains the Loveship tokens used by snip's native chrome.
type Theme struct {
	Name string

	Neutral0, Neutral5, Neutral10, Neutral20, Neutral30, Neutral40    uint32
	Neutral50, Neutral60, Neutral70, Neutral80, Neutral90, Neutral100 uint32

	AppBG, SurfaceMain, SurfaceElevated, SurfaceHigher, SurfaceHighest uint32
	Divider, DividerLight, Overlay                                     uint32

	ControlBG, ControlBGDisabled, ControlBGHover, ControlBGPressed uint32
	ControlBorder, ControlBorderDisabled, ControlBorderHover       uint32
	ControlBorderFocus, ControlIcon, ControlIconDisabled           uint32
	ControlPlaceholder, ControlText, ControlTextDisabled           uint32

	Icon, IconActive, IconDisabled, IconHover              uint32
	TextPrimary, TextSecondary, TextTertiary, TextDisabled uint32
	TextCritical                                           uint32

	Primary5, Primary10, Primary20, Primary50, Primary60, Primary70       uint32
	PrimaryContrast                                                       uint32
	Critical5, Critical10, Critical20, Critical50, Critical60, Critical70 uint32
	CriticalContrast                                                      uint32
	TextOnPrimary                                                         uint32
	SelectionDashLight, SelectionDashDark, Shadow                         uint32

	ControlRadius, ContainerRadius int
	GridUnit                       int
	ShadowLevel1                   [2]ShadowLayer
	ShadowLevel2                   [3]ShadowLayer

	BodyFont, HeadingFont, ButtonFont FontSpec
}

// Color returns a color by semantic token role.
func (t Theme) Color(role ColorRole) uint32 {
	switch role {
	case ColorNeutral0:
		return t.Neutral0
	case ColorNeutral5:
		return t.Neutral5
	case ColorNeutral10:
		return t.Neutral10
	case ColorNeutral20:
		return t.Neutral20
	case ColorNeutral30:
		return t.Neutral30
	case ColorNeutral40:
		return t.Neutral40
	case ColorNeutral50:
		return t.Neutral50
	case ColorNeutral60:
		return t.Neutral60
	case ColorNeutral70:
		return t.Neutral70
	case ColorNeutral80:
		return t.Neutral80
	case ColorNeutral90:
		return t.Neutral90
	case ColorNeutral100:
		return t.Neutral100
	case ColorAppBG:
		return t.AppBG
	case ColorSurfaceMain:
		return t.SurfaceMain
	case ColorSurfaceElevated:
		return t.SurfaceElevated
	case ColorSurfaceHigher:
		return t.SurfaceHigher
	case ColorSurfaceHighest:
		return t.SurfaceHighest
	case ColorDivider:
		return t.Divider
	case ColorDividerLight:
		return t.DividerLight
	case ColorControlBG:
		return t.ControlBG
	case ColorControlBGDisabled:
		return t.ControlBGDisabled
	case ColorControlBGHover:
		return t.ControlBGHover
	case ColorControlBGPressed:
		return t.ControlBGPressed
	case ColorControlBorder:
		return t.ControlBorder
	case ColorControlBorderDisabled:
		return t.ControlBorderDisabled
	case ColorControlBorderHover:
		return t.ControlBorderHover
	case ColorControlBorderFocus:
		return t.ControlBorderFocus
	case ColorControlIcon:
		return t.ControlIcon
	case ColorControlIconDisabled:
		return t.ControlIconDisabled
	case ColorControlPlaceholder:
		return t.ControlPlaceholder
	case ColorControlText:
		return t.ControlText
	case ColorControlTextDisabled:
		return t.ControlTextDisabled
	case ColorIcon:
		return t.Icon
	case ColorIconActive:
		return t.IconActive
	case ColorIconDisabled:
		return t.IconDisabled
	case ColorIconHover:
		return t.IconHover
	case ColorTextPrimary:
		return t.TextPrimary
	case ColorTextSecondary:
		return t.TextSecondary
	case ColorTextTertiary:
		return t.TextTertiary
	case ColorTextDisabled:
		return t.TextDisabled
	case ColorTextCritical:
		return t.TextCritical
	case ColorPrimary5:
		return t.Primary5
	case ColorPrimary10:
		return t.Primary10
	case ColorPrimary20:
		return t.Primary20
	case ColorPrimary50:
		return t.Primary50
	case ColorPrimary60:
		return t.Primary60
	case ColorPrimary70:
		return t.Primary70
	case ColorPrimaryContrast:
		return t.PrimaryContrast
	case ColorCritical5:
		return t.Critical5
	case ColorCritical10:
		return t.Critical10
	case ColorCritical20:
		return t.Critical20
	case ColorCritical50:
		return t.Critical50
	case ColorCritical60:
		return t.Critical60
	case ColorCritical70:
		return t.Critical70
	case ColorCriticalContrast:
		return t.CriticalContrast
	case ColorTextOnPrimary:
		return t.TextOnPrimary
	case ColorSelectionDashLight:
		return t.SelectionDashLight
	case ColorSelectionDashDark:
		return t.SelectionDashDark
	case ColorShadow:
		return t.Shadow
	default:
		panic(fmt.Sprintf("unknown theme color role %d", role))
	}
}

// Font returns the requested typography token.
func (t Theme) Font(role FontRole) FontSpec {
	switch role {
	case FontBody:
		return t.BodyFont
	case FontHeading:
		return t.HeadingFont
	case FontButton:
		return t.ButtonFont
	default:
		panic(fmt.Sprintf("unknown theme font role %d", role))
	}
}

func LightTheme() Theme {
	return Theme{
		Name:     "loveship-light",
		Neutral0: 0xFFFFFFFF, Neutral5: 0xFFFAFAFC, Neutral10: 0xFFF5F6FA,
		Neutral20: 0xFFEBEDF5, Neutral30: 0xFFE1E3EB, Neutral40: 0xFFCED0DB,
		Neutral50: 0xFFACAFBF, Neutral60: 0xFF6C6F80, Neutral70: 0xFF474A59,
		Neutral80: 0xFF303240, Neutral90: 0xFF1D1E26, Neutral100: 0xFF000000,
		AppBG: 0xFFF5F6FA, SurfaceMain: 0xFFFFFFFF, SurfaceElevated: 0xFFFAFAFC,
		SurfaceHigher: 0xFFF5F6FA, SurfaceHighest: 0xFFEBEDF5,
		Divider: 0xFFCED0DB, DividerLight: 0xFFE1E3EB, Overlay: 0xCC1D1E26,
		ControlBG: 0xFFFFFFFF, ControlBGDisabled: 0xFFFAFAFC,
		ControlBGHover: 0xFF6C6F80, ControlBGPressed: 0xFFEBEDF5,
		ControlBorder: 0xFFCED0DB, ControlBorderDisabled: 0xFFE1E3EB,
		ControlBorderHover: 0xFF6C6F80, ControlBorderFocus: 0xFF009ECC,
		ControlIcon: 0xFFACAFBF, ControlIconDisabled: 0xFFACAFBF,
		ControlPlaceholder: 0xFFACAFBF, ControlText: 0xFF303240,
		ControlTextDisabled: 0xFF6C6F80,
		Icon:                0xFF6C6F80, IconActive: 0xFF303240, IconDisabled: 0xFFACAFBF,
		IconHover:   0xFF474A59,
		TextPrimary: 0xFF303240, TextSecondary: 0xFF474A59,
		TextTertiary: 0xFF6C6F80, TextDisabled: 0xFFACAFBF,
		TextCritical: 0xFFAD0000,
		Primary5:     0xFFF5FDFF, Primary10: 0xFFE1F4FA, Primary20: 0xFFA0DDEE,
		Primary50: 0xFF009ECC, Primary60: 0xFF0086AD, Primary70: 0xFF006B8A,
		PrimaryContrast: 0xFFFFFFFF,
		Critical5:       0xFFFEF6F6, Critical10: 0xFFFDE1E1, Critical20: 0xFFFBB6B6,
		Critical50: 0xFFFF4242, Critical60: 0xFFE22A2A, Critical70: 0xFFAD0000,
		CriticalContrast: 0xFFFFFFFF, TextOnPrimary: 0xFFFFFFFF,
		SelectionDashLight: 0xFFFFFFFF, SelectionDashDark: 0xFF1D1E26,
		Shadow:        0xFF1D1E26,
		ControlRadius: 3, ContainerRadius: 6, GridUnit: 6,
		ShadowLevel1: [2]ShadowLayer{{OffsetY: 0, Blur: 3, Alpha: 13}, {OffsetY: 3, Blur: 6, Alpha: 26}},
		ShadowLevel2: [3]ShadowLayer{{OffsetY: 6, Blur: 12, Alpha: 13}, {OffsetY: 3, Blur: 12, Alpha: 26}, {Blur: 6, Alpha: 13}},
		BodyFont:     FontSpec{Family: "Segoe UI", Size: 14, Weight: 400},
		HeadingFont:  FontSpec{Family: "Segoe UI", Size: 18, Weight: 600},
		ButtonFont:   FontSpec{Family: "Segoe UI", Size: 14, Weight: 600},
	}
}

func DarkTheme() Theme {
	return Theme{
		Name:     "loveship-dark",
		Neutral0: 0xFFFFFFFF, Neutral5: 0xFFFAFAFC, Neutral10: 0xFFE1E3EB,
		Neutral20: 0xFFACAFBF, Neutral30: 0xFF6C6F80, Neutral40: 0xFF585B69,
		Neutral50: 0xFF474A59, Neutral60: 0xFF383B4A, Neutral70: 0xFF303240,
		Neutral80: 0xFF272833, Neutral90: 0xFF1D1E26, Neutral100: 0xFF000000,
		AppBG: 0xFF1D1E26, SurfaceMain: 0xFF272833, SurfaceElevated: 0xFF303240,
		SurfaceHigher: 0xFF303240, SurfaceHighest: 0xFF383B4A,
		Divider: 0xFF474A59, DividerLight: 0xFF383B4A, Overlay: 0xCC1D1E26,
		ControlBG: 0xFF272833, ControlBGDisabled: 0xFF383B4A,
		ControlBGHover: 0xFF383B4A, ControlBGPressed: 0xFFACAFBF,
		ControlBorder: 0xFF585B69, ControlBorderDisabled: 0xFF585B69,
		ControlBorderHover: 0xFFACAFBF, ControlBorderFocus: 0xFF48A4D0,
		ControlIcon: 0xFF6C6F80, ControlIconDisabled: 0xFF6C6F80,
		ControlPlaceholder: 0xFFACAFBF, ControlText: 0xFFFAFAFC,
		ControlTextDisabled: 0xFFACAFBF,
		Icon:                0xFFE1E3EB, IconActive: 0xFFFAFAFC, IconDisabled: 0xFF6C6F80,
		IconHover:   0xFFFAFAFC,
		TextPrimary: 0xFFFAFAFC, TextSecondary: 0xFFE1E3EB,
		TextTertiary: 0xFFACAFBF, TextDisabled: 0xFF6C6F80,
		TextCritical: 0xFFF78C77,
		Primary5:     0xFF2C394B, Primary10: 0xFF334052, Primary20: 0xFF3E586F,
		Primary50: 0xFF008ACE, Primary60: 0xFF48A4D0, Primary70: 0xFF7DBCDB,
		PrimaryContrast: 0xFFFFFFFF,
		Critical5:       0xFF3C343E, Critical10: 0xFF473943, Critical20: 0xFF6B4447,
		Critical50: 0xFFCC482D, Critical60: 0xFFE56248, Critical70: 0xFFF78C77,
		CriticalContrast: 0xFFFFFFFF, TextOnPrimary: 0xFFFFFFFF,
		SelectionDashLight: 0xFFFFFFFF, SelectionDashDark: 0xFF1D1E26,
		Shadow:        0xFF1D1E26,
		ControlRadius: 3, ContainerRadius: 6, GridUnit: 6,
		ShadowLevel1: [2]ShadowLayer{{OffsetY: 0, Blur: 3, Alpha: 13}, {OffsetY: 3, Blur: 6, Alpha: 26}},
		ShadowLevel2: [3]ShadowLayer{{OffsetY: 6, Blur: 12, Alpha: 13}, {OffsetY: 3, Blur: 12, Alpha: 26}, {Blur: 6, Alpha: 13}},
		BodyFont:     FontSpec{Family: "Segoe UI", Size: 14, Weight: 400},
		HeadingFont:  FontSpec{Family: "Segoe UI", Size: 18, Weight: 600},
		ButtonFont:   FontSpec{Family: "Segoe UI", Size: 14, Weight: 600},
	}
}

func scalePx(v int, scale float64) int {
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		scale = 1
	}
	return int(math.Round(float64(v) * scale))
}

func themeForMode(mode string, appsUseLightTheme bool) (Theme, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "light":
		return LightTheme(), nil
	case "dark":
		return DarkTheme(), nil
	case "auto":
		if appsUseLightTheme {
			return LightTheme(), nil
		}
		return DarkTheme(), nil
	default:
		return Theme{}, fmt.Errorf("invalid theme %q (use auto, light, or dark)", mode)
	}
}
