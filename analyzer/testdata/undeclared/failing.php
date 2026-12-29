<?php

namespace Undeclared\Failing;

final class Go
{
    public $kept;

    public function go()
    {
        return 1;
    }
}

final class Any
{
    public function __call($name, $arguments)
    {
        return $name;
    }
}

class Open
{
}

final class Words
{
    public function __toString()
    {
        return 'words';
    }
}

function useIt($x) { return $x->foo(); }
function needs($o) { return $o->go(); }
function mustBe($s) { return intdiv($s, 2); }
function plus($a) { return $a + 1; }
function minus($a, $b = 1) { $c = $b; return $c - $a; }
function negative($a) { return -$a; }
function stepped($a) { $a++; return $a; }
function writes($o) { $o->kept = 1; }
function appends($list) { $list[] = 1; return $list; }
function puts($list) { $list['a'] = 1; return $list; }
function runs($f) { return $f(); }
function makes($class) { return new $class(); }
function made($class) { return $class::create(); }
function copies($o) { return clone $o; }
function throws($e) { throw $e; }
function keyed($key) { return [$key => 1]; }
function texts($o) { return 'a' . $o; }
function inText($o) { return "is $o"; }
function spreads($all) { return [...$all]; }
function reads($all) { return $all[0]; }
function counts($all) { return count($all); }
function joins($all) { return implode(',', $all); }
function length($s) { return strlen($s); }
function later($o) { $first = is_object($o); $second = [$first, 1 + 2]; return $o->go() + count($second); }
function handsOn($o) { return needs($o); }
function handsFurther($o) { return handsOn($o); }
function handsTyped($n) { return typed($n); }
function typed(int $n): int { return $n; }
function maybe(?Go $go) { return $go->go(); }
function byDefault($o = null) { return $o->go(); }
function either(int|array $value) { return $value - 1; }
function assigned($o) { if ($o) { $other = 1; } else { $other = 2; } return $o->go() + $other; }
function circles($o, $n) { $made = $o->go(); return $n ? circles($o, $n - 1) : $made; }
function there($o) { return back($o); }
function back($o) { return there($o); }

final class Holder
{
    private $kept = 1;

    public function __construct($o = null)
    {
        $this->kept = $o->go();
    }

    public static function by($o)
    {
        return $o->go();
    }

    public function on($o)
    {
        $this->kept = 2;

        return $this->own($o);
    }

    private function own($o)
    {
        return $o->go();
    }
}

function guarded($o) { return is_object($o) ? $o->go() : 0; }
function returnsEarly($o) { if (!$o instanceof Go) { return 0; } return $o->go(); }
function tested($o) { return $o && $o->go(); }
function filled($o) { $o ??= new Go(); return $o->go(); }
function replaced($o) { $o = new Go(); return $o->go(); }
function normal($o) { if (!is_object($o)) { $o = new Go(); } return $o->go(); }
function caught($o) { try { return $o->go(); } catch (\Error $e) { return 0; } }
function nullsafe($o) { return $o?->go(); }
function quiet($o) { return $o->kept; }
function set($o) { return isset($o->kept) ? $o->go() : 0; }
function looped($all) { foreach ($all as $one) { $one->go(); } return 1; }
function generates($o) { yield $o->go(); }
function lazy($o) { return fn () => $o->go(); }
function asserts($o) { assert($o->go()); return 1; }
function leaves($o) { usesOther(); return $o->go(); }
function usesOther() { throw new \RuntimeException('left'); }
function referred($o) { $other = &$o; $other = new Go(); return $o->go(); }
function captured($o) { $set = function () use (&$o) { $o = new Go(); }; $set(); return $o->go(); }
function unpacks($all) { [$a, $b] = $all; return $a; }
function byReference(&$o) { return $o->go(); }
function many(...$all) { return $all->go(); }
function numbers($a, $b) { return $a + $b; }
function bits($a, $b) { return $a | $b; }
function first($text) { return $text[0]; }
function coerced(string $s) { return strlen($s); }

$failing = [
    fn() => useIt(3), fn() => useIt(null), fn() => useIt('a'), fn() => useIt([]), fn() => useIt(new Go()), fn() => useIt(1.5), fn() => useIt(true), fn() => useIt(fn() => 1),
    fn() => needs(null), fn() => needs(new Words()),
    fn() => mustBe('abc'), fn() => mustBe([]), fn() => mustBe('5 apples'), fn() => mustBe(new Go()),
    fn() => plus([]), fn() => plus('abc'), fn() => plus(new Go()), fn() => minus('x'), fn() => negative([]), fn() => stepped([1]),
    fn() => writes(null), fn() => writes('a'), fn() => appends(1), fn() => appends(new Go()), fn() => puts(1.5),
    fn() => runs(null), fn() => runs(1), fn() => runs(new Go()), fn() => makes(null), fn() => makes([]), fn() => made(1), fn() => copies('a'), fn() => throws('a'),
    fn() => keyed([]), fn() => keyed(new Go()), fn() => texts(new Go()), fn() => inText(new Go()), fn() => spreads('ab'), fn() => spreads(new Go()), fn() => reads(new Go()),
    fn() => counts(1), fn() => joins('a'), fn() => length([]), fn() => length(new Go()),
    fn() => later(1), fn() => handsOn(null), fn() => handsFurther(null), fn() => handsTyped('abc'), fn() => handsTyped(null),
    fn() => maybe(null), fn() => byDefault(), fn() => either([1]), fn() => assigned(1), fn() => circles(1, 2),
    fn() => new Holder(), fn() => new Holder(1), fn() => Holder::by(null), fn() => (new Holder(new Go()))->on(2),
];

$right = [
    fn() => useIt(new Any()), fn() => needs(new Go()), fn() => mustBe('5'), fn() => mustBe(null), fn() => mustBe(4.0), fn() => plus('5 apples'), fn() => plus(null), fn() => plus(true), fn() => minus('1'),
    fn() => negative(null), fn() => stepped('a'), fn() => stepped(null), fn() => writes(new Go()), fn() => appends(null), fn() => appends([]), fn() => appends(false), fn() => puts('a' ? [] : 1),
    fn() => runs('time'), fn() => runs(fn() => 1), fn() => runs([new Go(), 'go']), fn() => makes(Go::class), fn() => makes(new Go()), fn() => copies(new Go()),
    fn() => keyed(1.5), fn() => keyed(null), fn() => keyed(true), fn() => texts(new Words()), fn() => texts([]), fn() => texts(null), fn() => spreads([1]), fn() => spreads(new \ArrayObject([1])), fn() => reads(1), fn() => reads(null), fn() => reads(new \ArrayObject([1])),
    fn() => counts([]), fn() => counts(new \ArrayObject()), fn() => length(null), fn() => length(5), fn() => length(new Words()), fn() => handsTyped('5'), fn() => handsTyped(true),
    fn() => guarded(1), fn() => returnsEarly(1), fn() => tested(null), fn() => filled(null), fn() => replaced(1), fn() => normal(1), fn() => caught(1), fn() => nullsafe(null), fn() => quiet(1), fn() => set(1),
    fn() => looped([]), fn() => generates(1), fn() => lazy(1), fn() => asserts(new Go()), fn() => referred(1), fn() => captured(1), fn() => unpacks(1), fn() => unpacks(null),
    fn() => numbers([], []), fn() => bits('a', 'b'), fn() => first('a'), fn() => coerced(5),
];

function trying(): int
{
    try {
        return needs(null);
    } catch (\Error $e) {
        return 0;
    }
}

function open(Open $open, $unknown, ?Go $maybe): void
{
    useIt($open);
    useIt($unknown);
    needs($maybe);
    needs($maybe ?? 1);
}

function twoWays(bool $ok): void
{
    needs($ok ? 1 : 'a');
    needs($ok ? 1 : new Go());
    there(1);
    leaves(1);
}

function keeps($n) { static $n = 4; return $n + 1; }

function keepsOther($n) { static $kept = 4; return $n + $kept + 1; }

function kept(): void
{
    keeps([]);
    keepsOther(4);
}
