<?php

use Illuminate\Support\Arr;

$rows = [[1], ['a' => 'x', 'b' => 'y'], [5 => null, 6 => 1], [[], 1], [0], [false]];

foreach ($rows as $row) {
    $default = new stdClass();
    if (Arr::first($row, null, $default) !== $row[array_key_first($row)]) {
        return false;
    }
}

return true;
