//go:build !js

// Package components holds reusable OwnSlides UI primitives generated with ownframegen.
package components

import (
	"bytes"
	"strings"
)

//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in button.html -out button_gen.go -pkg components -bind Button -func RenderButton
//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in tab.html -out tab_gen.go -pkg components -bind Tab -func RenderTab
//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in field.html -out field_gen.go -pkg components -bind Field -func RenderField
//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in badge.html -out badge_gen.go -pkg components -bind Badge -func RenderBadge
//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in thumb.html -out thumb_gen.go -pkg components -bind Thumb -func RenderThumb
//go:generate go run github.com/chinmay-sawant/ownframe/cmd/ownframegen -in section.html -out section_gen.go -pkg components -bind Section -func RenderSection

// Button is a reusable button primitive.
type Button struct {
	ID    string
	Label string
	Class string
	Style string
}

// NewButton builds a styled Button for the given variant ("ghost", "secondary", "primary", "danger", "chip").
func NewButton(id, label, variant string, active, compact bool) Button {
	var cls strings.Builder
	cls.WriteString("os-btn")
	switch variant {
	case "primary":
		cls.WriteString(" os-btn-primary")
	case "secondary":
		cls.WriteString(" os-btn-secondary")
	case "danger":
		cls.WriteString(" os-btn-danger")
	case "chip":
		cls.WriteString(" os-btn-chip")
	default:
		cls.WriteString(" os-btn-ghost")
	}
	if compact {
		cls.WriteString(" os-btn-sm")
	}
	if active {
		cls.WriteString(" os-active")
	}
	return Button{
		ID:    id,
		Label: label,
		Class: cls.String(),
	}
}

// HTML renders the Button using the ownframegen-compiled template.
func (b Button) HTML() string {
	var buf bytes.Buffer
	_ = RenderButton(&buf, &b)
	return buf.String()
}

// Tab is a reusable inspector tab primitive.
type Tab struct {
	ID    string
	Label string
	Class string
}

// NewTab builds a styled Tab.
func NewTab(id, label string, active bool) Tab {
	cls := "os-tab"
	if active {
		cls = "os-tab os-tab-active"
	}
	return Tab{ID: id, Label: label, Class: cls}
}

// HTML renders the Tab using the ownframegen-compiled template.
func (t Tab) HTML() string {
	var buf bytes.Buffer
	_ = RenderTab(&buf, &t)
	return buf.String()
}

// Field is a reusable labeled input primitive.
type Field struct {
	ID          string
	Label       string
	Value       string
	Placeholder string
	Class       string
}

// NewField builds a styled Field ("text" or "code" variant).
func NewField(id, label, value, placeholder string, mono bool) Field {
	cls := "os-input"
	if mono {
		cls = "os-input os-input-mono"
	}
	return Field{
		ID:          id,
		Label:       label,
		Value:       value,
		Placeholder: placeholder,
		Class:       cls,
	}
}

// HTML renders the Field using the ownframegen-compiled template.
func (f Field) HTML() string {
	var buf bytes.Buffer
	_ = RenderField(&buf, &f)
	return buf.String()
}

// Badge is a reusable compact status indicator pill.
type Badge struct {
	ID    string
	Label string
	Class string
}

// NewBadge builds a styled Badge ("ok", "warn", or "neutral").
func NewBadge(id, label, tone string) Badge {
	cls := "os-badge"
	switch tone {
	case "ok":
		cls += " os-badge-ok"
	case "warn":
		cls += " os-badge-warn"
	default:
		cls += " os-badge-neutral"
	}
	return Badge{ID: id, Label: label, Class: cls}
}

// HTML renders the Badge using the ownframegen-compiled template.
func (b Badge) HTML() string {
	var buf bytes.Buffer
	_ = RenderBadge(&buf, &b)
	return buf.String()
}

// Thumb is a reusable slide thumbnail card primitive with real miniature preview content.
type Thumb struct {
	ID         string
	Number     string
	Title      string
	Meta       string
	Bg         string
	Class      string
	Preview    string
	Subline    string
	Accent     string
	Ink, Muted string
}

// NewThumb builds a styled Thumb card with real miniature slide preview text.
func NewThumb(id, number, title, meta, bg string, active bool) Thumb {
	cls := "os-thumb"
	if active {
		cls = "os-thumb os-thumb-active"
	}
	return Thumb{
		ID:      id,
		Number:  number,
		Title:   title,
		Meta:    meta,
		Bg:      bg,
		Class:   cls,
		Preview: title,
		Accent:  "#62dfbf", Ink: "#f1f5f9", Muted: "#94a3b8",
	}
}

// HTML renders the Thumb using the ownframegen-compiled template.
func (t Thumb) HTML() string {
	var buf bytes.Buffer
	_ = RenderThumb(&buf, &t)
	return buf.String()
}

// Section is a reusable micro-header primitive for inspector and sidebar groups.
type Section struct {
	Title string
}

// HTML renders the Section header using the ownframegen-compiled template.
func (s Section) HTML() string {
	var buf bytes.Buffer
	_ = RenderSection(&buf, &s)
	return buf.String()
}

// Stylesheet returns the single unified CSS design system for all OwnSlides components.
func Stylesheet() string {
	return `
.os-section-hdr{font-size:13px;font-weight:700;color:#fafafa;margin:4px 0 1px;padding-top:8px;border-top:1px solid #282828;}
.os-section-hdr:first-child{margin-top:0;padding-top:0;border-top:none;}
.os-btn{display:inline-block;height:36px;padding:0 13px;border:1px solid transparent;border-radius:6px;font-family:sans-serif;font-size:13px;font-weight:600;line-height:34px;text-align:center;cursor:pointer;white-space:nowrap;color:#f5f5f5;background:#191919;transition:background-color 140ms ease-out;}
.os-btn-sm{height:31px;padding:0 8px;font-size:12px;font-weight:600;line-height:29px;}
.os-btn-ghost{background:transparent;color:#d5d5d5;}
.os-btn-secondary{border-color:#323232;background:#171717;}
.os-btn-chip{border-color:#2a2a2a;background:#151515;color:#e5e5e5;}
.os-btn:hover{background:#303030;color:white;}
.os-btn-primary{background:#86efd0;color:#04150f;padding:0 15px;}
.os-btn-primary:hover{background:#b5ffe7;}
.os-btn-danger{background:#241315;color:#ffb2bc;}
.os-btn-danger:hover{background:#482327;color:white;}
.os-btn.os-active{background:#15392e;color:#98ffdb;border-color:#347662;}
.os-btn:focus-visible,.os-tab:focus-visible{outline:2px solid #94efcf;outline-offset:1px;}
.os-btn:active{background:#23443a;}
.os-tab{flex:1;height:32px;line-height:32px;text-align:center;font-size:12px;font-weight:600;color:#bdbdbd;cursor:pointer;border-radius:6px;}
.os-tab:hover{background:#191919;color:white;}
.os-tab.os-tab-active{color:#a1ffde;background:#133128;}

.os-field{display:flex;flex-direction:column;gap:3px;min-width:0;}
.os-label{font-size:12px;font-weight:500;color:#bcbcbc;}
.os-input{width:100%;height:30px;line-height:28px;padding:0 8px;background:#030303;color:#eaeaea;border:1px solid #323232;border-radius:5px;font-size:12px;font-family:sans-serif;}
.os-input:focus{outline:none;border-color:#62dfbf;background:#000000;}
.os-input-mono{font-family:monospace;color:#c0dad3;}

/* Status badge — clean dot-style pill without heavy border */
.os-badge{display:inline-block;height:20px;padding:0 8px;border-radius:99px;font-size:10px;font-weight:600;line-height:20px;white-space:nowrap;}
.os-badge-ok{background:#182e24;color:#6dd5a1;}
.os-badge-warn{background:#2f2818;color:#e6c07b;}
.os-badge-neutral{background:#262626;color:#c4c8da;}

/* Slide thumbnails — miniature real content preview */
.os-thumb{display:flex;flex-direction:column;gap:5px;padding:5px;border:none;flex-shrink:0;border-radius:6px;background:transparent;cursor:pointer;}
.os-thumb:hover{background:#181818;}
.os-thumb.os-thumb-active{background:#11231e;}
.os-thumb-row{display:flex;align-items:flex-start;gap:7px;}
.os-thumb-num{width:13px;font-size:10px;font-weight:600;color:#bcbcbc;text-align:right;padding-top:2px;flex-shrink:0;}
.os-thumb-frame{flex:1;height:70px;border-radius:4px;box-shadow:0 4px 12px rgba(0,0,0,0.42);padding:7px 8px;display:flex;flex-direction:column;justify-content:space-between;overflow:hidden;}
.os-thumb.os-thumb-active .os-thumb-frame{outline:2px solid #62dfbf;outline-offset:1px;}
.os-thumb-bar{width:24px;height:3px;border-radius:2px;}
.os-thumb-pv-title{font-size:10px;font-weight:700;color:#f1f5f9;line-height:1.2;max-height:26px;overflow:hidden;white-space:normal;}
.os-thumb-pv-sub{font-size:8px;color:#94a3b8;overflow:hidden;white-space:nowrap;}
.os-thumb-info{display:flex;justify-content:space-between;align-items:center;padding-left:20px;}
.os-thumb-title{font-size:11px;font-weight:600;color:#e2e2e2;overflow:hidden;white-space:nowrap;}
.os-thumb-meta{font-size:9px;color:#ababab;text-transform:uppercase;letter-spacing:0.3px;}
`
}
