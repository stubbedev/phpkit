<?php

namespace LeftByErrors;

function leaf(int $n): int
{
    if ($n > 1) {
        throw new \ValueError('x');
    }

    return $n;
}

function middle(int $n): int
{
    return leaf($n);
}

function outer(int $n): int
{
    return middle($n);
}

function variable(int $n): int
{
    $e = new \ValueError('x');
    if ($n > 1) {
        throw $e;
    }

    return $n;
}

function callsVariable(int $n): int
{
    return variable($n);
}

function given(\Error $e): never
{
    throw $e;
}

function callsGiven(): never
{
    given(new \Error('x'));
}

function rethrown(int $n): int
{
    try {
        return intdiv(1, $n);
    } catch (\DivisionByZeroError $e) {
        throw $e;
    }
}

function callsRethrown(int $n): int
{
    return rethrown($n);
}

function made(): \Error
{
    return new \Error('x');
}

function throwsMade(): never
{
    throw made();
}

function callsMade(): never
{
    throwsMade();
}

final class Chain
{
    private Chain $next;

    public function __construct()
    {
        $this->next = $this;
    }

    public static function make(): self
    {
        return new self();
    }

    public function first(int $n): int
    {
        return $n > 100 ? $this->second($n) : $this->third($n);
    }

    public function second(int $n): int
    {
        return $this->next->first(intdiv($n, 2));
    }

    public function third(int $n): int
    {
        throw new \TypeError((string) $n);
    }
}

function loops(int $n): int
{
    return Chain::make()->first($n);
}

function rethrowsAll(int $n): int
{
    try {
        return middle($n);
    } catch (\Throwable $e) {
        echo 'a';
        throw $e;
    }
}

function callsRethrowsAll(int $n): int
{
    return rethrowsAll($n);
}

function caught(int $n): int
{
    try {
        return middle($n);
    } catch (\ValueError) {
        return 0;
    }
}

function callsCaught(int $n): int
{
    return caught($n);
}

function catchesAll(int $n): int
{
    try {
        return rethrowsAll($n);
    } catch (\Error) {
        return 0;
    }
}

/** @throws \ValueError */
function declares(int $n): int
{
    return middle($n);
}

/** @return \Closure(): int */
function later(): \Closure
{
    return static fn (): int => 1;
}

function callsLater(): void
{
    later();
}
