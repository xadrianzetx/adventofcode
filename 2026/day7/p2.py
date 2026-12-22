from z3 import Real
from z3 import Solver


def maybe_define(
    name: str, variables: dict[str, tuple[Real, Real]]
) -> tuple[Real, Real]:
    if name not in variables:
        variables[name] = (Real(f"{name}_x"), Real(f"{name}_y"))

    return variables[name]


def add_constraint(
    line: str, s: Solver, variables: dict[str, tuple[Real, Real]]
) -> None:
    if "at" in line:
        line = line.replace(" is at ", ",")
        location, x, y = line.split(",")

        px, py = maybe_define(location, variables)

        s.add(px == int(x), py == int(y))

    elif "between" in line:
        line = line.replace(" is between ", ",").replace(" and ", ",")
        location, a, b = line.split(",")

        px, py = maybe_define(location, variables)
        ax, ay = maybe_define(a, variables)
        bx, by = maybe_define(b, variables)

        s.add(ax + bx == 2 * px, ay + by == 2 * py)

    else:
        line = line.replace(" is ", ",").replace(" from ", ",")
        location, offset_x, offset_y, origin = line.split(",")

        px, py = maybe_define(location, variables)
        origin_x, origin_y = maybe_define(origin, variables)

        s.add(origin_x + int(offset_x) == px, origin_y + int(offset_y) == py)


with open("input", "r") as file:
    data = file.readlines()

variables = {}
s = Solver()

for line in data:
    add_constraint(line.strip(), s, variables)

s.check()
m = s.model()
print(f"Part 2: {m[variables['X'][0]]},{m[variables['X'][1]]}")
