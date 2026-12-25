<?php

use Illuminate\Support\Arr;
use Illuminate\Support\Collection;

$rows = [[1, 2], ['a' => 'x', 'b' => 'y'], [5 => null, 6 => 1], [[], 1]];
$any = static fn (mixed $value, mixed $key): bool => true;

foreach ($rows as $row) {
    $iterated = (static function () use ($row): Generator {
        yield from $row;
    })();
    $values = array_values($row);
    if (Arr::from($row) !== $row
        || Arr::first($row, $any) !== $values[0]
        || Arr::last($row) !== $values[1]
        || Arr::last($row, $any) !== $values[1]
        || Arr::last($iterated) !== $values[1]
        || Arr::last(new ArrayIterator($row), $any) !== $values[1]
        || Arr::last(new Collection($row)) !== $values[1]) {
        return false;
    }
}

return true;
