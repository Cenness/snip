//go:build windows

package main

import "testing"

func TestResizeSelectionCrossesAndRecovers(t *testing.T) {
	e := editor{
		img:        NewImg(100, 100),
		resizeBase: Rect{20, 20, 80, 80},
		handleIdx:  4,
	}

	e.resizeSelection(10, 10)
	if !e.hasSel || e.sel != (Rect{10, 10, 20, 20}) {
		t.Fatalf("crossed selection = %+v, hasSel=%v", e.sel, e.hasSel)
	}
	e.resizeSelection(70, 65)
	if !e.hasSel || e.sel != (Rect{20, 20, 70, 65}) {
		t.Fatalf("resized selection did not recover from its original anchor: %+v", e.sel)
	}
	e.resizeSelection(20, 20)
	if e.hasSel || !e.sel.Empty() {
		t.Fatalf("zero-size selection should be cleared: %+v, hasSel=%v", e.sel, e.hasSel)
	}
	e.resizeSelection(60, 60)
	if !e.hasSel || e.sel != (Rect{20, 20, 60, 60}) {
		t.Fatalf("selection did not recover after crossing zero size: %+v", e.sel)
	}
}

func TestDeleteCancelsAnnotationDrag(t *testing.T) {
	e := editor{
		anns:     []*Annotation{{Kind: KindLine}},
		selAnn:   0,
		dragMode: dragMoveAnn,
		dragAnn:  0,
	}
	e.deleteAnn(0)
	if len(e.anns) != 0 || e.dragMode != dragNone || e.dragAnn != -1 {
		t.Fatalf("deleting a dragged annotation left stale state: anns=%d mode=%d dragAnn=%d", len(e.anns), e.dragMode, e.dragAnn)
	}
}

func TestDimModifiersAndDedicatedTool(t *testing.T) {
	e := editor{
		cfg:     &Config{Editor: EditorCfg{PixelateSize: 4}},
		size:    2,
		scale:   1,
		startX:  10,
		startY:  10,
		curX:    30,
		curY:    20,
		penPts:  []Pt{{10, 10}, {20, 15}},
		color:   0xFFFF0000,
	}

	e.tool = ToolPen
	if annotation := e.buildShape(keyMods{alt: true}); annotation.Dim {
		t.Fatal("Alt should not dim pen strokes")
	}
	e.tool = ToolPixelate
	if annotation := e.buildShape(keyMods{alt: true}); annotation.Dim {
		t.Fatal("Alt should not dim pixelate regions")
	}
	e.tool = ToolRect
	if annotation := e.buildShape(keyMods{alt: true}); !annotation.Dim {
		t.Fatal("Alt should continue dimming rectangles")
	}
	e.tool = ToolDimArea
	annotation := e.buildShape(keyMods{})
	if annotation.Kind != KindDimArea || !annotation.Dim || annotation.ShapeRect() != (Rect{10, 10, 30, 20}) {
		t.Fatalf("dim-area tool produced %+v", annotation)
	}
}
