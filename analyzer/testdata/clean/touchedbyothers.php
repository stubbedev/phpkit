<?php

namespace TouchedByOthers;

class Counter
{
    public int $n = 0;

    public function run(callable $callable): void
    {
        $callable();
    }

    public static function runStatic(callable $callable): void
    {
        $callable();
    }

    public function suspended(): bool
    {
        $this->n = 1;
        \Fiber::suspend();
        return $this->n === 1;
    }
}

function raise(Counter $counter): void
{
    $counter->n = 2;
}

/** @return \Generator<int, int> */
function raising(Counter $counter): \Generator
{
    yield 1;
    $counter->n = 2;
    yield 2;
}

function byGenerator(Counter $counter): bool
{
    $counter->n = 1;
    foreach (raising($counter) as $step) {
        echo $step;
    }
    return $counter->n === 1;
}

function byHeldGenerator(Counter $counter): bool
{
    $steps = raising($counter);
    $counter->n = 1;
    $steps->next();
    return $counter->n === 1;
}

function mapped(Counter $counter): bool
{
    $counter->n = 1;
    array_map(function (Counter $given): void { $given->n = 2; }, [$counter]);
    return $counter->n === 1;
}

function mappedByName(Counter $counter): bool
{
    $counter->n = 1;
    array_map(raise(...), [$counter]);
    return $counter->n === 1;
}

function sorted(Counter $counter): bool
{
    $counter->n = 1;
    $counters = [$counter, new Counter()];
    usort($counters, function (Counter $left, Counter $right): int {
        $left->n = 2;
        $right->n = 2;
        return 0;
    });
    return $counter->n === 1;
}

function walked(Counter $counter): bool
{
    $counter->n = 1;
    $counters = [$counter];
    array_walk($counters, function (Counter $given): void { $given->n = 2; });
    return $counter->n === 1;
}

/** @return list<Counter> */
function filtered(Counter $counter): array
{
    $counter->n = 1;
    $left = array_filter([$counter], function (Counter $given): bool {
        $given->n = 2;
        return true;
    });
    return $counter->n === 1 ? [] : array_values($left);
}

function byMethod(Counter $counter, Counter $other, callable $callable): bool
{
    $counter->n = 1;
    $other->run($callable);
    return $counter->n === 1;
}

function byStaticMethod(Counter $counter, callable $callable): bool
{
    $counter->n = 1;
    Counter::runStatic($callable);
    return $counter->n === 1;
}

function suspended(Counter $counter): bool
{
    $counter->n = 1;
    \Fiber::suspend();
    return $counter->n === 1;
}

function resumed(Counter $counter): bool
{
    $fiber = new \Fiber(function () use ($counter): void {
        \Fiber::suspend();
        $counter->n = 2;
    });
    $fiber->start();
    $counter->n = 1;
    $fiber->resume();
    return $counter->n === 1;
}
