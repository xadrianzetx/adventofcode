from z3 import Solver, Real


def maybe_define(name: str, defines: dict[str, Real]) -> None:
    if f"{name}_x" in defines and f"{name}_y" in defines:
        return

    defines[f"{name}_x"] = Real(f"{name}_x")
    defines[f"{name}_y"] = Real(f"{name}_y")


def add_constraint(line: str, s: Solver, defines: dict[str, Real]) -> None:
    if "at" in line:
        line = line.replace(" is at ", ",")
        point, x, y = line.split(",")
        maybe_define(point, defines)
        px = defines[f"{point}_x"]
        py = defines[f"{point}_y"]
        s.add(px == int(x), py == int(y))

    elif "between" in line:
        line = line.replace(" is between ", ",").replace(" and ", ",")
        point, a, b = line.split(",")

        maybe_define(point, defines)
        maybe_define(a, defines)
        maybe_define(b, defines)

        px = defines[f"{point}_x"]
        py = defines[f"{point}_y"]
        ax = defines[f"{a}_x"]
        ay = defines[f"{a}_y"]
        bx = defines[f"{b}_x"]
        by = defines[f"{b}_y"]

        s.add(ax + bx == 2 * px, ay + by == 2 * py)

    else:
        line = line.replace(" is ", ",").replace(" from ", ",")
        point, x, y, node = line.split(",")

        maybe_define(point, defines)
        maybe_define(node, defines)

        px = defines[f"{point}_x"]
        py = defines[f"{point}_y"]
        nodex = defines[f"{node}_x"]
        nodey = defines[f"{node}_y"]

        s.add(nodex + int(x) == px)
        s.add(nodey + int(y) == py)


with open("input", "r") as file:
    data = file.readlines()

defines = {}
s = Solver()

for line in data:
    add_constraint(line.strip(), s, defines)

s.check()
m = s.model()
print(
    "Part 2:", ",".join([str(item) for item in [m[defines["X_x"]], m[defines["X_y"]]]])
)
