<?php

namespace Features\OpenShapeLoops;

use function PHPStan\dumpType;

/**
 * @param list<string> $all
 * @param array{calls: 0, name: string, ...} $new
 */
function counted(array $all, array $new): void
{
    $n = [];
    foreach ($all as $k) {
        if (!isset($n[$k])) {
            $n[$k] = $new;
        }
        ++$n[$k]['calls'];
        $n[$k]['name'] .= $k;
    }
    dumpType($n);
}

/** @param array{calls: 0, late?: string, ...<string, bool>} $n */
function alone(array $n): void
{
    while (rand(0, 9) > 0) {
        ++$n['calls'];
        $n['late'] = 1;
    }
    dumpType($n);
}

/** @param array{in: array{}, ...} $n */
function nested(array $n): void
{
    while (rand(0, 9) > 0) {
        $n['in'] = [$n['in']];
    }
    dumpType($n);
}

/** @param array{calls: 0, ...} $n */
function added(array $n): void
{
    while (rand(0, 9) > 0) {
        ++$n['calls'];
        $n['late'] = 1;
    }
    dumpType($n);
}

counted(['a', 'b', 'a'], ['calls' => 0, 'name' => '', 'more' => null]);
alone(['calls' => 0, 'more' => true]);
nested(['in' => [], 'more' => 1]);
added(['calls' => 0, 'more' => 1]);
