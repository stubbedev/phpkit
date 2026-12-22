<?php

namespace Inspect\LoopShapes;

/** @param array<int> $xs */
function grow(array $xs, bool $flag): void
{
    $branches = ['i' => 0];
    foreach ($xs as $x) {
        if ($flag) {
            $branches['a'] = $x;
        } else {
            $branches['b'] = $x;
        }
    }
    echo count($branches);
    $counter = [0, 0];
    foreach ($xs as $x) {
        $counter[1]++;
    }
    echo count($counter);
    $record = ['i' => 0, 'l' => [], 'n' => null];
    foreach ($xs as $x) {
        $record['i']++;
        $record['l'][] = $x;
        $record['n'] = $record['i'];
    }
    echo count($record);
    $filled = [];
    foreach ($xs as $x) {
        $filled['k'] = $x;
        if (isset($filled['j'])) {
            $filled['j']++;
        } else {
            $filled['j'] = 0;
        }
    }
    echo count($filled);
    $lazy = null;
    foreach ($xs as $x) {
        if ($lazy === null) {
            $lazy = ['a' => 0];
        }
        $lazy['a']++;
    }
    var_dump($lazy);
}
