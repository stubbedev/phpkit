<?php

namespace FileMatch;

$letter = match (rand(0, 2)) {
    0 => 'a',
    1 => 'b',
    2 => 'c',
};
$short = fn (int $n): string => match ($n) {
    1 => 'a',
};
if ($argc === -1) {
    $missed = match (rand(0, 2)) {
        1 => 'a',
        2 => 'b',
    };
}
