struct Waypoints<'a> {
    program: &'a [u8],
    index: usize,
    availability: [u32; 6],
}

impl<'a> Waypoints<'a> {
    const fn from(data: &'a [u8]) -> Self {
        let mut idx = 0;
        let mut availability = [0; 6];

        while idx < data.len() {
            let position = waypoint_to_position(data[idx]);
            availability[position as usize] += 1;
            idx += 1;
        }

        Self {
            program: data,
            index: 0,
            availability,
        }
    }

    const fn available(&self) -> bool {
        let mut index = 0;

        while index < self.availability.len() {
            if self.availability[index] > 0 {
                return true;
            }
            index += 1
        }

        false
    }

    const fn next_from_program(&mut self) -> u32 {
        let waypoint = self.program[self.index];
        let position = waypoint_to_position(waypoint);

        self.availability[position as usize] -= 1;
        self.index += 1;

        position
    }

    const fn furthest_from_position(&mut self, position: u32) -> u32 {
        let mut candidate = position;
        loop {
            if self.availability[candidate as usize] > 0 {
                self.availability[candidate as usize] -= 1;
                return candidate;
            }

            if candidate > 0 {
                candidate -= 1;
            } else {
                candidate = (self.availability.len() - 1) as u32;
            }
        }
    }
}

const fn waypoint_to_position(waypoint: u8) -> u32 {
    match waypoint {
        b'r' => 0,
        b'o' => 1,
        b'y' => 2,
        b'g' => 3,
        b'b' => 4,
        b'v' => 5,
        _ => unreachable!(),
    }
}

const fn distance_between(current_position: u32, new_position: u32) -> u32 {
    if current_position >= new_position {
        6 - current_position + new_position
    } else {
        new_position - current_position
    }
}

const fn standard_program(data: &[u8]) -> u32 {
    let mut waypoints = Waypoints::from(data);

    let mut position = 0;
    let mut distance = 0;

    while waypoints.available() {
        let new_position = waypoints.next_from_program();
        distance += distance_between(position, new_position);
        position = new_position;
    }

    distance
}

const fn rearranged_program(data: &[u8]) -> u32 {
    let mut waypoints = Waypoints::from(data);

    let mut position = 0;
    let mut distance = 0;

    while waypoints.available() {
        let new_position = waypoints.furthest_from_position(position);
        distance += distance_between(position, new_position);
        position = new_position;
    }

    distance
}

fn main() {
    const RESULT: (u32, u32) = {
        let data = include_bytes!("input");
        (standard_program(data), rearranged_program(data))
    };

    println!("Part 1: {}", RESULT.0);
    println!("Part 2: {}", RESULT.1);
}
