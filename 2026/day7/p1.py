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
    origin: str
    offset_x: int
    offset_y: int


type Instruction = At | Between | From


def parse(line: str) -> tuple[str, Instruction]:
    if "at" in line:
        location, x, y = line.replace(" is at ", ",").split(",")
        return location, At(x=int(x), y=int(y))

    elif "between" in line:
        location, a, b = (
            line.replace(" is between ", ",").replace(" and ", ",").split(",")
        )
        return location, Between(a, b)

    else:
        location, offset_x, offset_y, origin = (
            line.replace(" is ", ",").replace(" from ", ",").split(",")
        )
        return location, From(origin, offset_x=int(offset_x), offset_y=int(offset_y))


def coordinates_of(target: str, locations: dict[str, Instruction]) -> tuple[int, int]:
    match locations[target]:
        case At(x, y):
            return x, y

        case Between(a, b):
            ax, ay = coordinates_of(a, locations)
            bx, by = coordinates_of(b, locations)
            return (ax + bx) // 2, (ay + by) // 2

        case From(origin, offset_x, offset_y):
            origin_x, origin_y = coordinates_of(origin, locations)
            return origin_x + offset_x, origin_y + offset_y


with open("input", "r") as file:
    data = file.readlines()

locations = {}
for line in data:
    location, instruction = parse(line.strip())
    locations[location] = instruction

coordinates = coordinates_of("SHOVEL", locations)
print(f"Part 1: {coordinates[0]},{coordinates[1]}")
