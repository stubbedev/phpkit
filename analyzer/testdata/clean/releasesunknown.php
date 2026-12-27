<?php

namespace Releases;

final class Dying
{
    public ?object $inner = null;

    public function __construct(private ?\Closure $call = null)
    {
    }

    public function __destruct()
    {
        if ($this->call !== null) {
            ($this->call)();
        }
    }
}

final class Box
{
    public function __construct(public mixed $held)
    {
    }
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function overwritten(int &$n, mixed $any): void
{
    $n = 5;
    $any = null;
    show($n === 5);
}

function gone(int &$n, object $any): void
{
    $n = 5;
    unset($any);
    show($n === 5);
}

/** @param list<mixed> $all */
function item(int &$n, array $all): void
{
    $n = 5;
    unset($all[0]);
    show($n === 5);
}

/** @param array<mixed> $all */
function whole(int &$n, array $all): void
{
    $n = 5;
    $all = [];
    show($n === 5);
}

function boxed(int &$n, Box $box): void
{
    $n = 5;
    $box->held = null;
    show($n === 5);
}

function closure(int &$n, \Closure $f): void
{
    $n = 5;
    $f = null;
    show($n === 5);
}

function loops(int &$n, mixed $any): void
{
    $n = 5;
    foreach ([1] as $any) {
    }
    show($n === 5);
}

function takes(mixed $any): void
{
}

function handed(int &$n, \Closure $make): void
{
    $any = $make();
    $n = 5;
    takes($any);
    show($n === 5);
}

function scalar(int &$n, int $k, string $text): void
{
    $n = 5;
    $k = 1;
    $text = '';
    show($n === 5);
}

function kept(int &$n, mixed $any): void
{
    $other = $any;
    $n = 5;
    $any = null;
    show($n === 5);
}

function tested(int &$n, mixed $any): void
{
    $n = 5;
    if (is_string($any)) {
        $any = null;
        show($n === 5);
    }
}

function local(int &$n, \Closure $make): void
{
    $f = function () use ($make): void {
        $held = $make();
    };
    $n = 5;
    $f();
    show($n === 5);
}

$n = 5;
$zero = function () use (&$n): void {
    $n = 0;
};
$make = fn (): object => new Dying($zero);
overwritten($n, $make());
gone($n, $make());
item($n, [$make()]);
whole($n, [$make()]);
boxed($n, new Box($make()));
closure($n, (function (object $held): \Closure { return function () use ($held): void {}; })($make()));
loops($n, $make());
handed($n, $make);
scalar($n, 2, 'a');
kept($n, $make());
tested($n, 'a');
local($n, $make);
