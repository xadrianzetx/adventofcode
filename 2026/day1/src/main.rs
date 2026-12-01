struct Counter<'a> {
    data: &'a [u8],
    index: usize,
}

impl<'a> Counter<'a> {
    const fn from(data: &'a [u8]) -> Self {
        Counter { data, index: 0 }
    }

    const fn count(&mut self) -> ItemCounts {
        let mut counts = [0; 1000];

        while self.index < self.data.len() {
            let item = self.number();
            counts[item as usize] += 1;
        }

        ItemCounts::from(counts)
    }

    const fn number(&mut self) -> u32 {
        let mut acc = 0;

        while self.data[self.index] != b'\n' {
            acc *= 10;
            acc += self.data[self.index] as u32 - b'0' as u32;
            self.index += 1;
        }

        self.index += 1;
        acc
    }
}

struct ItemCounts {
    counts: [u32; 1000],

    most_common: [(u32, u32); 3],
    least_common: [(u32, u32); 3],
}

impl ItemCounts {
    const fn from(counts: [u32; 1000]) -> Self {
        Self {
            counts,
            most_common: [(0, 0); 3],
            least_common: [(0, 999); 3],
        }
    }

    const fn frequencies(&mut self) {
        let mut item = 0;

        while item < self.counts.len() {
            let count = self.counts[item];
            self.most_common(item as u32, count);
            self.least_common(item as u32, count);
            item += 1;
        }
    }

    const fn most_common(&mut self, item: u32, count: u32) {
        let mut index = 0;
        let mut elem = (item, count);

        while index < self.most_common.len() {
            if count > self.most_common[index].1 {
                std::mem::swap(&mut elem, &mut self.most_common[index]);
            }

            index += 1;
        }
    }

    const fn least_common(&mut self, item: u32, count: u32) {
        let mut index = 0;
        let mut elem = (item, count);

        while index < self.least_common.len() {
            if count < self.least_common[index].1 && count > 0 {
                std::mem::swap(&mut elem, &mut self.least_common[index]);
            }

            index += 1;
        }
    }
}

fn main() {
    const RESULT: (u32, u32) = {
        let data = include_bytes!("input");
        let mut counter = Counter::from(data);

        let mut counts = counter.count();
        counts.frequencies();

        let most_common =
            counts.most_common[0].0 * counts.most_common[1].0 * counts.most_common[2].0;
        let least_common =
            counts.least_common[0].0 * counts.least_common[1].0 * counts.least_common[2].0;

        (most_common, least_common)
    };

    println!("Part 1: {}", RESULT.0);
    println!("Part 2: {}", RESULT.1);
}
