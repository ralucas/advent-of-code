//! By convention, root.zig is the root source file when making a library.
const std = @import("std");
const _1: type = @import("2025/1/main.zig");

pub fn run() !void {
    try _1.part_one();
}
