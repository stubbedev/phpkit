<?php

namespace ForeignCallsProven;

final class Point
{
    private int $x;

    public function __construct(int $x)
    {
        $this->x = $x;
    }

    public function x(): int
    {
        return $this->x;
    }

    public function move(): void
    {
        $this->x = twice(2);
    }
}

interface Source
{
    public function read(): int;
}

function twice(int $n): int
{
    $all = [$n, $n];
    return count($all);
}

/** @param array<string, int> $all */
function add(array &$all, int $n): void
{
    $all['k'] = twice($n);
}

function replace(array &$all): void
{
    $all['k'] = 1;
}

function again(int $n): int
{
    return $n < 1 ? 0 : again(0);
}

function choose(array &$all, string $name): void
{
    $value = constant($name);
    if (is_int($value)) {
        $all[$value] = true;
    }
}

function chosen(int &$n): int
{
    $n = 1;
    $all = [];
    choose($all, 'PHP_INT_SIZE');
    return $n;
}

function harmless(int &$n): int
{
    $n = 1;
    twice(1);
    $point = new Point(2);
    $point->x();
    $point->move();
    $all = [];
    add($all, 2);
    new \SplQueue();
    return $n;
}

function foreign(int &$n, Source $source): int
{
    $n = 1;
    $source->read();
    return $n;
}

function recursive(int &$n): int
{
    $n = 1;
    again(1);
    return $n;
}

function destroying(int &$n, array $all): int
{
    $n = 1;
    replace($all);
    return $n;
}

function rebuilding(int &$n, object $any): int
{
    $n = 1;
    $any->__construct();
    return $n;
}

final class Dying
{
    public function __construct(private \Closure $call)
    {
    }

    public function __destruct()
    {
        ($this->call)();
    }
}

function writesBeside(bool &$go, \Closure $stop): bool
{
    $all = [new Dying($stop)];
    $go = true;
    $all[] = 2;
    $all['o'] = 3;
    return $go === true;
}
