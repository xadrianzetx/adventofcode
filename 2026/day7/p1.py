from dataclasses import dataclass


@dataclass
class At:
    x: int
    y: int


@dataclass
class Between:
    a: str
    b: str


@dataclass
class From:
    node: str
    offset_x: int
    offset_y: int


def parse(line: str) -> tuple[str, At | Between | From]:
    if "at" in line:
        line = line.replace(" is at ", ",")
        point, x, y = line.split(",")
        return point, At(x=int(x), y=int(y))

    elif "between" in line:
        line = line.replace(" is between ", ",").replace(" and ", ",")
        point, a, b = line.split(",")
        return point, Between(a, b)

    else:
        line = line.replace(" is ", ",").replace(" from ", ",")
        point, x, y, node = line.split(",")
        return point, From(node, offset_x=int(x), offset_y=int(y))


def solve(nodes: dict[str, At | Between | From], target: str) -> tuple[int, int]:
    match nodes[target]:
        case At(x, y):
            return x, y

        case Between(a, b):
            xa, ya = solve(nodes, a)
            xb, yb = solve(nodes, b)
            return (xa + xb) // 2, (ya + yb) // 2

        case From(node, offset_x, offset_y):
            xn, yn = solve(nodes, node)
            return xn + offset_x, yn + offset_y


with open("input", "r") as file:
    data = file.readlines()

nodes = {}
for line in data:
    point, node = parse(line.strip())
    nodes[point] = node

result = solve(nodes, "SHOVEL")
print(f"Part 1: {result[0]},{result[1]}")
