const MAP_SIZE: (usize, usize) = (141, 141);

struct Map {
    map: [[u8; MAP_SIZE.1]; MAP_SIZE.0],
    height: i32,
    width: i32,
}

impl Map {
    const fn from(data: &[u8]) -> Self {
        let mut map = [[0; MAP_SIZE.1]; MAP_SIZE.0];

        let mut data_index = 0;
        let mut map_index = 0;

        while data_index < data.len() {
            if data[data_index] != b'\n' {
                let col = map_index % MAP_SIZE.0;
                let row = (map_index - col) / MAP_SIZE.0;
                map[row][col] = data[data_index];
                map_index += 1;
            }

            data_index += 1;
        }

        Self {
            map,
            height: MAP_SIZE.0 as i32,
            width: MAP_SIZE.1 as i32,
        }
    }
}

const fn is_square(left_top: (i32, i32), column_offset: i32, row_offset: i32, map: &Map) -> bool {
    let positions = [
        (left_top.0 + row_offset, left_top.1 + column_offset),
        (
            left_top.0 + row_offset + column_offset,
            left_top.1 + column_offset - row_offset,
        ),
        (left_top.0 + column_offset, left_top.1 - row_offset),
    ];

    let mut index = 0;
    while index < positions.len() {
        let (x, y) = positions[index];
        let out_of_bounds = x < 0 || x >= map.width || y < 0 || y >= map.height;

        if out_of_bounds || map.map[x as usize][y as usize] == b'.' {
            return false;
        }

        index += 1;
    }

    true
}

const fn count_squares_starting_at(
    left_top: (i32, i32),
    map: &Map,
    allow_rotations: bool,
) -> usize {
    let corner = map.map[left_top.0 as usize][left_top.1 as usize];

    if corner == b'.' {
        return 0;
    }

    let max_column_offset = map.width - left_top.1;
    let mut max_row_offset = map.height - left_top.0;
    if !allow_rotations {
        max_row_offset = 0;
    }

    let mut count = 0;
    let mut column_offset = 1;
    let mut row_offset = 0;

    while column_offset <= max_column_offset {
        while row_offset <= max_row_offset {
            if is_square(left_top, column_offset, row_offset, map) {
                count += 1;
            }

            row_offset += 1;
        }

        row_offset = 0;
        column_offset += 1
    }

    count
}

const fn find_squares(map: &Map, allow_rotations: bool) -> usize {
    let mut total = 0;

    let mut y = 0;
    let mut x = 0;

    while y < map.height {
        while x < map.width {
            total += count_squares_starting_at((y, x), map, allow_rotations);
            x += 1;
        }

        x = 0;
        y += 1;
    }

    total
}

#[allow(long_running_const_eval)]
fn main() {
    const RESULT: (usize, usize) = {
        let data = include_bytes!("input");
        let map = Map::from(data);

        (find_squares(&map, false), find_squares(&map, true))
    };

    println!("Part 1: {}", RESULT.0);
    println!("Part 2: {}", RESULT.1);
}
