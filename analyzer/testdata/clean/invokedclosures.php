<?php

namespace Clean\InvokedClosures;

function unknown(\Closure $c): bool
{
    $v = 1;
    $c->__invoke($v);

    return $v === 1;
}

function nullable(?\Closure $c): bool
{
    $v = 1;
    $c?->__invoke($v);

    return $v === 1;
}

function item(\Closure $c): bool
{
    $v = ['k' => 1];
    $c->__invoke($v['k']);

    return $v['k'] === 1;
}

function known(): bool
{
    $v = 1;
    $c = function (int &$x): void {
        $x = 2;
    };
    $c->__invoke($v);

    return $v === 1;
}

function captured(): bool
{
    $v = 1;
    $c = function () use (&$v): void {
        $v = 2;
    };
    $c->__invoke();

    return $v === 1;
}

final class Held
{
    public int $n = 1;

    public function own(\Closure $c): bool
    {
        $this->n = 1;
        $c->__invoke();

        return $this->n === 1;
    }
}

$change = function (mixed &$x): void {
    $x = 2;
};
$held = new Held();
var_dump(unknown($change), nullable($change), item($change), known(), captured(), $held->own(function () use ($held): void {
    $held->n = 2;
}));
