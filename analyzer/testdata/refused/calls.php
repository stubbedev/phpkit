<?php

namespace App\Refused;

function named($x) { return $x->name(); }
function follows($x) { return named($x); }
function either($x, $y) { if ($y) { return $x->a(); } return $x->b(); }
function each($x) { foreach ([1, 2] as $i) { $x->foo($i); } }
function calls($x) { return $x(); }
function sets($x) { $x->p = 1; return $x; }
function subtracts($a, $b) { return $a - $b; }
function length($x) { return strlen($x); }
function counts(\Countable $all): int { return count($all); }
function toCounts($x) { return counts($x); }
function andNamed($x) { return $x && $x->name(); }

function tested($x) { return is_object($x) ? $x->name() : $x; }
function replaced($x) { $x = new \ArrayObject([$x]); return $x->count(); }
function sometimes($x, $y) { if ($y) { $x->name(); } return $y; }
function eachOf($x, array $all) { foreach ($all as $i) { $x->foo($i); } }
function caught($x) { try { return $x->name(); } catch (\Error $e) { return null; } }
function later($x) { return function () use ($x) { return $x->name(); }; }
function yields($x) { yield $x->name(); }
function merges($a, $b) { return $a + $b; }
function lends($x) { change($x); return $x->count(); }
function change(&$x) { $x = new \ArrayObject(); }
function shares($x) { $y = &$x; $y = new \ArrayObject(); return $x->count(); }
function orElse($x) { return ($x ?? new \ArrayObject())->count(); }
function leaves($x) { if ($x === 3) { exit(0); } return $x->name(); }

class Open
{
    public function named($x) { return $x->name(); }
    public function own(): void { $this->named(3); }
}

class Overriding extends Open
{
    public function named($x) { return $x; }
}

final class Closed
{
    public function named($x, $y = 1) { return $x->name($y); }
    public static function shared($x) { return $x->name(); }
}

trait Passing
{
    public function pass(): void { length(self::VALUE); }
}

final class PassesList
{
    use Passing;
    private const VALUE = [];
}

final class PassesName
{
    use Passing;
    private const VALUE = 'a';
}

function r1(): void { named(3); }
function r2(): void { named(null); }
function r3(): void { follows('a'); }
function r4(): void { either(3, true); }
function r5(): void { each(1.5); }
function r6(): void { calls(null); }
function r7(): void { sets(false); }
function r8(): void { subtracts(1, []); }
function r9(): void { length([]); }
function r10(): void { toCounts(3); }
function r12(): void { (new Closed())->named(y: 2, x: 3); }
function r13(): void { Closed::shared([]); }
function r14(): void { (new Open())->named(3); }
function r15(): void { try { named(3); } finally { echo 'left'; } }
function r16(bool $first): void { $value = $first ? 3 : 'a'; named($value); }

function s1(): void { tested(3); }
function s2(): void { replaced(3); }
function s3(): void { sometimes(3, false); }
function s4(): void { eachOf(3, []); }
function s5(): void { caught(3); }
function s6(): void { later(3); }
function s7(): void { yields(3); }
function s8(): void { merges([], []); }
function s9(): void { lends(3); }
function s10(): void { shares(3); }
function s11(): void { orElse(null); }
function s12(): void { leaves(3); }
function s13(): void { (new Overriding())->own(); }
function s14(): void { andNamed(0); }
function s15(): void { length(3); }
function s16(): void { named(new class { public function name(): string { return 'a'; } }); }
function s17(int|\Closure $x): void { calls($x); }

function u1(): void { andNamed(3); }
function u2(): void { foreach ([0, 1] as $x) { length($x === 1 ? [] : 'a'); } }
