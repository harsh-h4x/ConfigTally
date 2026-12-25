"""Render a terminal-style GIF from an actual ConfigTally run on public examples.

Run from the repository root after building ./configtally; optional Pillow
is only required to regenerate the artwork, not to use ConfigTally.
"""
from pathlib import Path
import subprocess

from PIL import Image, ImageDraw, ImageFont

args = ["./configtally", "-policy", "examples/policy.json", "-format",
        "json-summary", "examples/before.json", "examples/after.json"]
run = subprocess.run(args, capture_output=True, text=True, check=False)
if run.returncode != 1 or run.stderr:
    raise SystemExit("Expected synthetic comparison with exit code 1")
lines = ["$ ./configtally -policy examples/policy.json -format json-summary \\",
         "    examples/before.json examples/after.json"]
out = run.stdout.rstrip("\n").splitlines()
footer = f"exit status: {run.returncode} (unexpected changes)"
Path("docs/demo-output.txt").write_text("\n".join(lines + out + [footer]) + "\n")

font = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf", 19)
heading = ImageFont.truetype("/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf", 16)
def frame(show_output):
    img = Image.new("RGB", (1050, 360), "#0b1322")
    d = ImageDraw.Draw(img)
    d.rounded_rectangle((6, 6, 1044, 354), radius=14, outline="#365573", width=2)
    d.rectangle((8, 8, 1042, 45), fill="#162b40")
    for n, color in enumerate(("#ea7075", "#f2cc60", "#5ce1d2")):
        px=24+n*21
        d.ellipse((px, 20, px+11,31),fill=color)
    d.text((100,18), "ConfigTally 0.3.0 | recorded CLI output | synthetic fixtures", font=heading, fill="#d0e7ef")
    y = 59
    for line in lines:
        d.text((20,y), line, font=font, fill="#5ce1d2")
        y += 25
    if show_output:
        for line in out:
            d.text((20,y), line, font=font, fill="#d6e7f0")
            y += 26
        d.text((20,320), footer, font=heading, fill="#f2cc60")
    return img.quantize(colors=16)

frames = [frame(False), frame(True)]
frames[0].save("assets/demo.gif", save_all=True, append_images=frames[1:], duration=[1800,4200], loop=0, optimize=True)
