<?php

namespace OpenedShapes;

/** @param array<string, int> $given */
function opened(array $given): int
{
    $known = ['index' => 1, 'show' => 2];
    foreach ($given as $name => $value) {
        $known[$name] = $value;
    }
    return $known['index'] + $known['loop'];
}

/** @param array{index: int, ...<string, int>} $told */
function told(array $told): int
{
    return $told['index'] + $told['loop'];
}

/** @param array<string, int> $given */
function added(array $given): int
{
    $given['index'] = 1;
    return $given['index'] + $given['loop'];
}

function closed(): int
{
    $known = ['index' => 1];
    return $known['index'] + $known['loop'];
}
