<?php

namespace UndefinedReferences;

use function PHPStan\dumpType;

function number(int &$x): void { $x = 1; }
function nullable(?int &$x): void { $x = 1; }
function defaulted(int &$x = 5): void { $x = 1; }
function nullDefault(int &$x = null): void { $x = 1; }
function untyped(&$x): void { $x = 1; }
function any(mixed &$x): void { $x = 1; }
function either(int|string &$x): void { $x = 1; }
function union(int|null $first, int|string|null &$x): void { $x = 1; }
/** @param array<int> $x */
function documented(&$x): void { $x = []; }
function listed(array &$x): void { $x = []; }
/** @param-out int $x */
function output(string &$x): void { $x = 1; }
function variadic(int &...$x): void { $x[0] = 1; }

class Holder
{
    public function __construct(int &$z) { $z = 2; }
    public static function shared(string &$q): void { $q = ''; }
    public function own(self &$q): void { $q = $this; }
}

function refused(bool $c, Holder $holder): void
{
    number($a);
    dumpType($a);
    defaulted($b);
    either($d);
    listed($e);
    output($f);
    dumpType($f);
    variadic($g, $h);
    number(x: $i);
    new Holder($j);
    Holder::shared($k);
    $holder->own($l);
    if ($c) {
        $m = 1;
    }
    number($m);
    number($m);
    $name = 'UndefinedReferences\number';
    $name($n);
}

function accepted(bool $c): void
{
    nullable($a);
    nullDefault($b);
    untyped($d);
    any($e);
    documented($f);
    union(1, $g);
    if ($c) {
        $h = 1;
    }
    nullable($h);
    $i = 1;
    number($i);
    preg_match('/a/', 'a', $j);
    settype($k, 'int');
    extract(['l' => 1]);
    number($l);
}
