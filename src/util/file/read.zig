const std = @import("std");
const io= std.Io;

pub fn read(path: []u8) []u8 {
    const file = try io.cwd().readFile(path, buffer: []u8)
}