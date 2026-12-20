#!/usr/bin/env python3
"""
Reusable native Feishu Whiteboard OpenAPI raw JSON builder for hjm-feishu-board.
Guarantees:
- Every card/node carries its own built-in rich_text (text moves 100% with the shape).
- Sections use parent_id nesting with valid style fields (no forbidden border_color on section).
- Connectors attach via attached_object with native captions.
- All custom hex colors set *_color_type=1 and required theme_*_code=-1 fields.
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

LIGHT_131_THEME = {
    "canvas_bg": "#ffffff",
    "title": "#1f2329",
    "subtitle": "#4e5969",
    "footer": "#646a73",
    "zones": {
        "blue": "#f0f5ff",
        "green": "#f1f9f2",
        "peach": "#fff6ee",
        "purple": "#f5f2ff",
        "rose": "#fff3f2",
        "gray": "#f7f8fa",
    },
    "caption_bg": "#ffffff",
    "caption_fg": "#1f2329",
}

DARK_SOLID_THEME = {
    "canvas_bg": "#1e222d",
    "title": "#f8fafc",
    "subtitle": "#cbd5e1",
    "footer": "#cbd5e1",
    "zones": {
        "region": "#252b3b",
        "blue": "#22304a",
        "vpc": "#212d42",
        "peach": "#332924",
        "green": "#1f332e",
        "purple": "#28263b",
        "purple_deep": "#312c4d",
    },
    "caption_bg": "#2b3b59",
    "caption_fg": "#f8fafc",
}

CARD_PALETTE = {
    # (fill, border, title_color, sub_color, body_color)
    "blue":   ("#4e83fd", "#3370ff", "#ffffff", "#e8f0ff", "#dce8ff"),
    "indigo": ("#6e59f7", "#5642e0", "#ffffff", "#ebe7ff", "#e0daff"),
    "green":  ("#42b955", "#2f9e44", "#ffffff", "#e6f9e9", "#daf6de"),
    "teal":   ("#15998e", "#0e7f76", "#ffffff", "#dff7f4", "#d2f2ee"),
    "amber":  ("#e8911a", "#cc7a0d", "#ffffff", "#fff3e0", "#ffebd0"),
    "slate":  ("#646a73", "#50565f", "#ffffff", "#e5e7eb", "#dcdfe6"),
    "red":    ("#e54d42", "#c7382e", "#ffffff", "#ffeceb", "#ffdedb"),
    "coral":  ("#fde2e2", "#f76964", "#1f2329", "#5c3d3c", "#1f2329"),
}


def make_rich_text(
    title: str,
    subtitle: str = "",
    lines: list[str] | None = None,
    title_size: int = 15,
    sub_size: int = 11,
    body_size: int = 11,
    title_color: str = "#ffffff",
    sub_color: str = "#e8f0ff",
    body_color: str = "#dce8ff",
    title_weight: str = "bold",
    sub_weight: str = "regular",
    spacer: bool = False,
) -> tuple[str, dict]:
    lines = lines or []
    paragraphs = []
    plain_lines = [title]

    def _para(txt: str, fsize: int, fweight: str, col: str) -> dict:
        return {
            "elements": [{
                "element_type": 0,
                "text_element": {
                    "text": txt,
                    "text_style": {
                        "font_size": fsize,
                        "font_weight": fweight,
                        "italic": False,
                        "line_through": False,
                        "text_color": col,
                        "underline": False,
                    },
                },
            }],
            "indent": 0,
            "list_begin_index": 0,
            "paragraph_type": 0,
            "quote": False,
        }

    paragraphs.append(_para(title, title_size, title_weight, title_color))
    if subtitle:
        plain_lines.append(subtitle)
        paragraphs.append(_para(subtitle, sub_size, sub_weight, sub_color))
    if lines:
        if spacer:
            plain_lines.append("")
            paragraphs.append({
                "elements": [], "indent": 0, "list_begin_index": 0, "paragraph_type": 0, "quote": False
            })
        for ln in lines:
            plain_lines.append(ln)
            paragraphs.append(_para(ln, body_size, "regular", body_color))

    return "\n".join(plain_lines), {"paragraphs": paragraphs}


class NativeBoardBuilder:
    def __init__(self) -> None:
        self.nodes: list[dict] = []
        self.abs_pos: dict[str, tuple[float, float, float, float]] = {}
        self.z = 1

    def add_section(
        self,
        nid: str,
        parent_id: str | None,
        abs_x: float,
        abs_y: float,
        w: float,
        h: float,
        fill_color: str,
        header_text: str = "",
        header_color: str = "#1f2329",
        header_align: str = "left",
        radius: int = 8,
    ) -> None:
        self.abs_pos[nid] = (abs_x, abs_y, w, h)
        if parent_id:
            px, py, _, _ = self.abs_pos[parent_id]
            rel_x, rel_y = abs_x - px, abs_y - py
        else:
            rel_x, rel_y = abs_x, abs_y

        node: dict = {
            "id": nid,
            "type": "section",
            "x": rel_x,
            "y": rel_y,
            "width": w,
            "height": h,
            "angle": 0,
            "locked": False,
            "z_index": self.z,
            "section": {"title": ""},
            "style": {
                "border_color_type": 0,
                "border_opacity": 100,
                "border_radius": {
                    "bottom_left": radius, "bottom_right": radius,
                    "top_left": radius, "top_right": radius,
                },
                "border_style": "solid",
                "border_width": "extra_narrow",
                "fill_color": fill_color,
                "fill_color_type": 1,
                "fill_opacity": 100,
            },
        }
        if parent_id:
            node["parent_id"] = parent_id
        self.z += 1
        self.nodes.append(node)

        if header_text:
            hx = abs_x + (w / 2 - min(w - 24, 180) / 2) if header_align == "center" else abs_x + 14
            hw = min(w - 24, 180) if header_align == "center" else (w - 28)
            self.add_label(
                nid=f"a_{nid}_hdr",
                parent_id=nid,
                abs_x=hx,
                abs_y=abs_y + 8,
                w=hw,
                h=24,
                text=header_text,
                font_size=14,
                color=header_color,
                weight="bold",
                align=header_align,
            )

    def add_label(
        self,
        nid: str,
        parent_id: str,
        abs_x: float,
        abs_y: float,
        w: float,
        h: float,
        text: str,
        font_size: int = 14,
        color: str = "#1f2329",
        weight: str = "bold",
        align: str = "left",
    ) -> None:
        px, py, _, _ = self.abs_pos[parent_id]
        plain, rich = make_rich_text(title=text, title_size=font_size, title_color=color, title_weight=weight)
        self.nodes.append({
            "id": nid,
            "type": "text_shape",
            "parent_id": parent_id,
            "x": abs_x - px,
            "y": abs_y - py,
            "width": w,
            "height": h,
            "angle": 0,
            "z_index": self.z,
            "text": {
                "angle": 0,
                "font_size": font_size,
                "font_weight": weight,
                "horizontal_align": align,
                "italic": False,
                "line_through": False,
                "rich_text": rich,
                "text": plain,
                "text_background_color_type": 0,
                "text_color": color,
                "text_color_type": 1,
                "theme_text_background_color_code": -1,
                "theme_text_color_code": -1,
                "underline": False,
                "vertical_align": "mid",
            },
        })
        self.z += 1

    def add_shape(
        self,
        nid: str,
        parent_id: str,
        abs_x: float,
        abs_y: float,
        w: float,
        h: float,
        title: str,
        subtitle: str = "",
        lines: list[str] | None = None,
        style: str | None = "blue",
        shape_type: str = "round_rect",
        fill_color: str | None = None,
        border_color: str | None = None,
        title_color: str | None = None,
        sub_color: str | None = None,
        body_color: str | None = None,
        title_size: int = 15,
        sub_size: int = 11,
        body_size: int = 11,
        h_align: str = "center",
        radius: int = 8,
        border_width: str = "narrow",
        spacer: bool = False,
    ) -> None:
        self.abs_pos[nid] = (abs_x, abs_y, w, h)
        px, py, _, _ = self.abs_pos[parent_id]

        pf, pb, pt, ps, pbody = CARD_PALETTE[style or "blue"]
        fc = fill_color or pf
        bc = border_color or pb
        tc = title_color or pt
        sc = sub_color or ps
        bdc = body_color or pbody

        plain, rich = make_rich_text(
            title=title, subtitle=subtitle, lines=lines,
            title_size=title_size, sub_size=sub_size, body_size=body_size,
            title_color=tc, sub_color=sc, body_color=bdc, spacer=spacer,
        )

        style_obj: dict = {
            "border_color": bc,
            "border_color_type": 1,
            "border_opacity": 100,
            "border_style": "solid",
            "border_width": border_width,
            "fill_color": fc,
            "fill_color_type": 1,
            "fill_opacity": 100,
            "h_flip": False,
            "v_flip": False,
        }
        if shape_type == "round_rect":
            style_obj["border_radius"] = {
                "bottom_left": radius, "bottom_right": radius,
                "top_left": radius, "top_right": radius,
            }

        self.nodes.append({
            "id": nid,
            "type": "composite_shape",
            "parent_id": parent_id,
            "x": abs_x - px,
            "y": abs_y - py,
            "width": w,
            "height": h,
            "angle": 0,
            "locked": False,
            "z_index": self.z,
            "composite_shape": {"type": shape_type},
            "style": style_obj,
            "text": {
                "angle": 0,
                "font_size": title_size,
                "font_weight": "bold",
                "horizontal_align": h_align,
                "italic": False,
                "line_through": False,
                "rich_text": rich,
                "text": plain,
                "text_background_color_type": 0,
                "text_color": tc,
                "text_color_type": 1,
                "theme_text_background_color_code": -1,
                "theme_text_color_code": -1,
                "underline": False,
                "vertical_align": "mid",
            },
        })
        self.z += 1

    def add_connector(
        self,
        cid: str,
        parent_id: str,
        start_id: str,
        start_snap: str,
        start_rel: tuple[float, float],
        end_id: str,
        end_snap: str,
        end_rel: tuple[float, float],
        color: str = "#4e83fd",
        caption: str = "",
        caption_bg: str = "#ffffff",
        caption_fg: str = "#1f2329",
        shape: str = "right_angled_polyline",
        arrow_end: str = "line_arrow",
        border_style: str = "solid",
        border_width: str = "narrow",
        caption_pos: float = 0.5,
    ) -> None:
        captions_obj: dict = {"data": []}
        if caption:
            captions_obj["data"].append({
                "angle": 0,
                "font_size": 12,
                "font_weight": "bold",
                "horizontal_align": "center",
                "italic": False,
                "line_through": False,
                "text": caption,
                "text_background_color": caption_bg,
                "text_background_color_type": 1,
                "text_color": caption_fg,
                "text_color_type": 1,
                "underline": False,
                "vertical_align": "mid",
            })

        sref = {"id": start_id, "position": {"x": start_rel[0], "y": start_rel[1]}, "snap_to": start_snap}
        eref = {"id": end_id, "position": {"x": end_rel[0], "y": end_rel[1]}, "snap_to": end_snap}
        self.nodes.append({
            "id": cid,
            "type": "connector",
            "parent_id": parent_id,
            "angle": 0,
            "z_index": self.z,
            "style": {
                "border_color": color,
                "border_color_type": 1,
                "border_opacity": 100,
                "border_style": border_style,
                "border_width": border_width,
            },
            "connector": {
                "caption_auto_direction": False,
                "caption_position": caption_pos,
                "caption_position_type": 0,
                "captions": captions_obj,
                "shape": shape,
                "specified_coordinate": False,
                "start": {"arrow_style": "none", "attached_object": sref},
                "start_object": sref,
                "end": {"arrow_style": arrow_end, "attached_object": eref},
                "end_object": eref,
            },
        })
        self.z += 1

    def to_payload(self) -> dict:
        return {"nodes": self.nodes}

    def save(self, path: str | Path) -> Path:
        out = Path(path)
        out.write_text(json.dumps(self.to_payload(), ensure_ascii=False, indent=2), encoding="utf-8")
        return out


def _self_test() -> None:
    b = NativeBoardBuilder()
    b.add_section("t:root", None, 0, 0, 800, 400, DARK_SOLID_THEME["canvas_bg"])
    b.add_shape("o:a", "t:root", 40, 120, 180, 100, "Module A", subtitle="Sub", lines=["· Line 1"], style="blue")
    b.add_shape("o:b", "t:root", 340, 138, 64, 64, "M1", style="green", shape_type="ellipse")
    b.add_shape("o:g", "t:root", 520, 120, 100, 100, "Gate", style="slate", shape_type="diamond")
    b.add_connector("c:ab", "t:root", "o:a", "right", (1, 0.5), "o:b", "left", (0, 0.5), caption="Flow")
    payload = b.to_payload()
    for n in payload["nodes"]:
        if n["type"] == "section":
            assert "border_color" not in n["style"], "section must not set border_color"
        if n["type"] in ("composite_shape", "text_shape"):
            t = n["text"]
            assert t["text_color_type"] == 1
            assert t["theme_text_background_color_code"] == -1
            assert "rich_text" in t
    print(f"[PASS] native_board.py self-test passed ({len(payload['nodes'])} nodes)")


if __name__ == "__main__":
    if "--self-test" in sys.argv:
        _self_test()
