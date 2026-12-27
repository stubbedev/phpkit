<?php

namespace Agreed\DefinedVars;

final class P
{
    public function __construct(public string $label, public int $n = 0)
    {
    }

    public function m(int $a): void
    {
        \Agreed\shown(get_defined_vars());
    }
}

function direct(string $label, int $n = 0): P
{
    \Agreed\shown(get_defined_vars());

    return new P(...get_defined_vars());
}

function maybe(int $a, int ...$rest): void
{
    $b = 'x';
    if ($a > 1) {
        $c = 1.5;
    }
    unset($b);
    \Agreed\shown(get_defined_vars());
    $later = 1;
}

function open(int $a, array $given, string $name): void
{
    extract($given);
    \Agreed\shown(get_defined_vars());
}

function varvar(int $a, string $name): void
{
    $$name = 1;
    \Agreed\shown(get_defined_vars());
}

function included(int $a): void
{
    include 'x.php';
    \Agreed\shown(get_defined_vars());
}

function evaluated(int $a): void
{
    eval('$z = 1;');
    \Agreed\shown(get_defined_vars());
}

function none(): void
{
    \Agreed\shown(get_defined_vars());
}

function closures(int $a): void
{
    $f = function (int $x) use ($a): void {
        \Agreed\shown(get_defined_vars());
    };
}

function arrow(int $a): void
{
    $g = fn (int $y): array => get_defined_vars();
    \Agreed\shown($g(1));
}

/** @param list<string> $names */
function looped(array $names): void
{
    foreach ($names as $k => $v) {
        \Agreed\shown(get_defined_vars());
        $w = $v;
    }
}

function nested(int $a): void
{
    for ($i = 0; $i < 9; $i++) {
        $all = get_defined_vars();
    }
}

function onlyReader(string $view): string
{
    $title = 'a';

    return rendered($view, get_defined_vars());
}

/** @param array<string, mixed> $vars */
function rendered(string $view, array $vars): string
{
    return $view . count($vars);
}

function wrong(string $label, string $n): P
{
    return new P(...get_defined_vars());
}

function short(string $lable): P
{
    return new P(...get_defined_vars());
}
