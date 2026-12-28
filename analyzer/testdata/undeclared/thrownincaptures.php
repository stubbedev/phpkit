<?php

namespace Undeclared\ThrownInCaptures;

use RuntimeException;

function throwing($throws)
{
    if ($throws) {
        throw new RuntimeException('no');
    }
}

function catches(callable $callable)
{
    try {
        $callable();
    } catch (RuntimeException) {
    }
}

function replaces(&$value)
{
    $value = 'in callee';
    throwing(true);
    $value = 1;
}

function afterCatch($throws)
{
    $value = 1.5;
    $write = function () use (&$value, $throws) {
        $value = 'x';
        throwing($throws);
        $value = 2.5;
    };
    try {
        $write();
    } catch (RuntimeException) {
        $caught = $value;
    }
    $left = $value;

    return $left;
}

function inFinally($throws)
{
    $value = 1.5;
    $write = function () use (&$value, $throws) {
        $value = 'x';
        throwing($throws);
        $value = 2.5;
    };
    try {
        $write();
    } catch (RuntimeException) {
    } finally {
        $final = $value;
    }

    return $final;
}

function caughtElsewhere($throws)
{
    $value = 1.5;
    catches(function () use (&$value, $throws) {
        $value = 'x';
        throwing($throws);
        $value = 2.5;
    });
    $left = $value;

    return $left;
}

function startsAgain($throws)
{
    $value = 1.5;
    $starts = [];
    $write = function ($again) use (&$value, &$starts, $throws) {
        $start = $value;
        $starts[] = $start;
        $value = 'x';
        throwing($throws && !$again);
        $value = 2.5;
    };
    try {
        $write(false);
    } catch (RuntimeException) {
    }
    $write(true);
    $first = $starts;

    return $first;
}

function startsOver($throws)
{
    $value = 1.5;
    $starts = [];
    $write = function () use (&$value, &$starts, $throws) {
        $start = $value;
        $starts[] = $start;
        $value = 'x';
        throwing($throws);
        $value = 2.5;
    };
    try {
        $write();
    } catch (RuntimeException) {
        try {
            $write();
        } catch (RuntimeException) {
        }
    }
    $first = $starts;

    return $first;
}

function item($throws)
{
    $values = ['k' => 1.5];
    $write = function () use (&$values, $throws) {
        $values['k'] = 'x';
        throwing($throws);
        $values = ['k' => 2.5];
    };
    try {
        $write();
    } catch (RuntimeException) {
    }
    $left = $values['k'];

    return $left;
}

function nested($throws)
{
    $value = 1.5;
    $write = function () use (&$value, $throws) {
        $inner = function () use (&$value, $throws) {
            $value = 'x';
            throwing($throws);
            $value = 1;
        };
        $inner();
        $value = 2.5;
    };
    try {
        $write();
    } catch (RuntimeException) {
    }
    $left = $value;

    return $left;
}

function throughCallee()
{
    $value = 1.5;
    $write = function () use (&$value) {
        replaces($value);
        $value = 2.5;
    };
    try {
        $write();
    } catch (RuntimeException) {
    }
    $left = $value;

    return $left;
}

function throwsItself($throws)
{
    $value = 1.5;
    $write = function () use (&$value, $throws) {
        if ($throws) {
            $value = 'x';
            throw new RuntimeException('no');
        }
        $value = 2.5;
    };
    try {
        $write();
    } catch (RuntimeException) {
    }
    $left = $value;

    return $left;
}

function cannotThrow()
{
    $value = 1.5;
    $write = function () use (&$value) {
        $value = 'x';
        $value = 2.5;
    };
    $write();
    $left = $value;

    return $left;
}

function returned($throws)
{
    $value = 1.5;
    $write = function () use (&$value, $throws) {
        $value = 'x';
        throwing($throws);
        $value = 2.5;
    };
    try {
        $write();
        $left = $value;
    } catch (RuntimeException) {
        return null;
    }

    return $left;
}

function mapped(array $items)
{
    $value = 1.5;
    array_map(function ($item) use (&$value) {
        $value = 'x';
        $value = 2.5;

        return $item;
    }, $items);
    $left = $value;

    return $left;
}

function mappedAndReturned(array $items, $throws)
{
    $value = 1.5;
    try {
        array_map(function ($item) use (&$value, $throws) {
            $value = 'x';
            throwing($throws);
            $value = 2.5;

            return $item;
        }, $items);
        $left = $value;
    } catch (RuntimeException) {
        $caught = $value;

        return $caught;
    }

    return $left;
}

function runsOther($throws)
{
    $value = 1.5;
    $write = function () use (&$value) {
        $value = 'x';
        throwing(false);
        $value = 2.5;
    };
    try {
        throwing($throws);
    } catch (RuntimeException) {
        $caught = $value;

        return $caught;
    }
    $write();
    $left = $value;

    return $left;
}

foreach ([true, false] as $throws) {
    $afterCatch = afterCatch($throws);
    $inFinally = inFinally($throws);
    $caughtElsewhere = caughtElsewhere($throws);
    $startsAgain = startsAgain($throws);
    $startsOver = startsOver($throws);
    $item = item($throws);
    $nested = nested($throws);
    $throughCallee = throughCallee();
    $throwsItself = throwsItself($throws);
    $returned = returned($throws);
    $mappedAndReturned = mappedAndReturned([1, 2], $throws);
    $runsOther = runsOther($throws);
}
$cannotThrow = cannotThrow();
$mapped = mapped([1, 2]);
