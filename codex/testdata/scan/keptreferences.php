<?php

class Keeper
{
    private array $typed;

    private ?array $nullable;

    private $untyped;

    public function __construct(private int &$promoted)
    {
    }

    public function typed(array &$x): void
    {
        $this->typed = &$x;
    }

    public function otherType(array &$x): void
    {
        $this->nullable = &$x;
    }

    public function untyped(array &$x, array &$apart): void
    {
        $this->untyped = &$x;
    }

    public function item(array &$x): void
    {
        $this->untyped = &$x['a'];
    }

    public function byAlias(array &$x): void
    {
        $y = &$x;
        $this->untyped = &$y;
    }

    public function byForeach(array &$x): void
    {
        foreach ($x as &$item) {
            $this->untyped[] = &$item;
        }
    }

    public function inArray(array &$x): array
    {
        return [[&$x]];
    }

    public function inClosure(array &$x): Closure
    {
        return function () use (&$x) {
            $x = 1;
        };
    }

    public function itemsInClosure(array &$x): Closure
    {
        return function () use (&$x) {
            $x[] = 1;
        };
    }

    public function withinItself(array &$x): void
    {
        $item = &$x['a'];
        $x['b'] = [&$item];
    }

    public function rebound(array &$x, string $key): void
    {
        $x = &$x[$key];
        $x['a'] = 1;
    }

    public function intoAnother(array &$x, array &$out): void
    {
        $out['x'] = &$x;
    }

    public function byValue(array $x): void
    {
        $this->untyped = &$x;
    }

    public function local(array &$x): void
    {
        $y = &$x;
        $z = [&$x];
        $this->untyped = $x;
    }
}

function kept(array &$x): void
{
    $GLOBALS['x'] = &$x;
}

function &perCall(array &$x): Generator
{
    yield 1;
}

function shared(array &$x, array &$y): void
{
    static $all = [];
    global $other;
    $all[] = &$x;
    $other = &$y;
}

function handed(array &$x, array &$y, array &$z): void
{
    keep($x);
    keep([&$y]);
    keep(count($z));
}

function carried(array &$x): array
{
    $all = [];
    $all['x'] = &$x;
    $copy = ['all' => $all];
    return $copy;
}

function readInClosure(array &$x): Closure
{
    return function () use (&$x): int {
        return $x[0];
    };
}

function steppedInClosure(int &$x): Closure
{
    return function () use (&$x): void {
        $x++;
    };
}

function apart(array &$x): void
{
    $x[] = 1;
}
