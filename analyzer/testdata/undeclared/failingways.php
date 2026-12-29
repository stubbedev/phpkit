<?php

namespace Undeclared\FailingWays;

final class Go
{
    public array $kept = [];
    private int $count = 0;
    public function go(): int { return 1; }
    public function other(): int { return 2; }
    private function count(int $by): int { $this->count += $by; return $this->count; }
    public function counts($o) { $this->count(1); return $o->go(); }
    public function leaves($o) { $this->stop(); return $o->go(); }
    private function stop(): void { throw new \RuntimeException('stop'); }
    public static function make($o) { self::quiet(3); return $o->go(); }
    private static function quiet(int $n): int { return $n * 2; }
}

final class Text { public function __toString(): string { throw new \RuntimeException('text'); } }

function twoWays($o, bool $loud) { if ($loud) { return $o->go(); } else { return $o->other(); } }
function threeWays($o, int $n) { if ($n > 2) { return $o->go(); } elseif ($n > 1) { return $o->other(); } return 0; }
function allWays($o, int $n) { if ($n > 2) { $r = $o->go(); } elseif ($n > 1) { $r = $o->other(); } else { $r = $o->go(); } return $r; }
function oneWay($o, bool $loud) { if ($loud) { $o->go(); } return 0; }
function apart($o) { if (is_int($o)) { return $o + 1; } return $o->go(); }
function split($o) { if (is_int($o)) { return $o->go(); } else { return $o + 1; } }
function picks($o, bool $loud) { return $loud ? $o->go() : $o->other(); }
function picksOne($o, bool $loud) { return $loud ? $o->go() : 0; }
function matches($o, int $n) { return match ($n) { 1 => $o->go(), 2, 3 => $o->other() }; }
function matchesOne($o, int $n) { return match ($n) { 1 => $o->go(), default => 1 }; }

function afterLoop($o) { $sum = 0; foreach ([1, 2] as $n) { $sum += $n; } return $o->go() + $sum; }
function afterBreak($o) { $sum = 0; foreach ([1, 2] as $n) { if ($n > 1) { break; } $sum += $n; } return $o->go() + $sum; }
function afterReturn($o) { foreach ([1, 2] as $n) { if ($n > 1) { return 0; } } return $o->go(); }
function afterItems($o, $all) { foreach ($all as $n) { } return $o->go(); }
function afterList($o, array $all) { foreach ($all as $k => $n) { } return $o->go(); }
function afterFor($o) { $sum = 0; for ($i = 0; $i < 3; $i++) { $sum += $i; } return $o->go() + $sum; }
function afterWhile($o, int $n) { while ($n > 0) { $n--; } return $o->go(); }
function afterOnce($o, int $n) { do { $n--; } while ($n > 0); return $o->go(); }
function replacedIn($o) { foreach ([new Go()] as $o) { } return $o->go(); }
function replacedByKey($o) { foreach ([1] as $o => $n) { } return $o + 1; }
function endless($o, bool $on) { while (true) { if ($on) { return 1; } } return $o->go(); }

function afterTry($o) { $n = 0; try { $n = intdiv(4, 2); } catch (\Error $e) { $n = 1; } return $o->go() + $n; }
function caughtAway($o) { try { $o->go(); } catch (\Error $e) { return 1; } return 2; }
function returnsInTry($o) { try { return 1; } catch (\Error $e) { } return $o->go(); }
function returnsInCatch($o) { try { $n = intdiv(1, 0); } catch (\Error $e) { return 1; } return $o->go(); }
function caughtAs($o) { try { $n = intdiv(1, 0); } catch (\Error $o) { return 1; } return $o->go(); }
function finallyAsks($o) { try { $n = 1; } finally { $o->go(); } return $n; }

function plain(int $n): int { if ($n > 1) { return 1; } $n++; return $n; }
function afterPlain($o) { plain(2); return $o->go(); }
function throwing(): int { throw new \RuntimeException('left'); }
function afterThrowing($o) { throwing(); return $o->go(); }
function sometimes(bool $b): int { if ($b) { throw new \RuntimeException('left'); } return 1; }
function afterSometimes($o) { sometimes(true); return $o->go(); }
function writes(&$o): void { $o = new Go(); }
function afterWrites($o) { writes($o); return $o->go(); }
function exits(): void { exit; }
function takesText(string $s): int { return 1; }
function afterText($o, $t) { takesText($t); return $o->go(); }
function givesText($t): string { return $t; }
function afterGiven($o, $t) { givesText($t); return $o->go(); }
function yields() { yield throwing(); }
function afterYields($o) { yields(); return $o->go(); }
function creates($o) { new Go(); return $o->go(); }
function around(int $n): int { return $n > 0 ? around($n - 1) : 0; }
function afterAround($o) { around(2); return $o->go(); }
function parses($o) { json_decode('{', false, 512, JSON_THROW_ON_ERROR); return $o->go(); }
function switches($o, int $n) { switch ($n) { case 1: $n = 2; break; default: $n = 3; } return $o->go(); }
function switchesOut($o, int $n) { switch ($n) { case 1: return 1; default: $n = 3; } return $o->go(); }
function calls($f) { return $f->go(); }
function adds($f) { return $f + 1; }

$go = new Go();
$failing = [
    static fn () => twoWays(1, true),
    static fn () => allWays('a', 1),
    static fn () => split(1),
    static fn () => picks([], true),
    static fn () => matches(1, 1),
    static fn () => matches(1, 9),
    static fn () => afterLoop(1),
    static fn () => afterBreak(1),
    static fn () => afterList(1, [1]),
    static fn () => afterFor(1),
    static fn () => afterWhile(1, 2),
    static fn () => afterOnce(1, 2),
    static fn () => afterTry(1),
    static fn () => finallyAsks(1),
    static fn () => afterPlain(1),
    static fn () => afterYields(1),
    static fn () => creates(1),
    static fn () => switches(1, 1),
    static fn () => $go->counts(1),
    static fn () => Go::make(1),
    static fn () => calls(static fn () => 1),
    static fn () => adds(static fn () => 1),
];
$right = [
    static fn () => twoWays(new Go(), true),
    static fn () => threeWays(1, 1),
    static fn () => allWays(new Go(), 1),
    static fn () => oneWay(1, false),
    static fn () => apart(1),
    static fn () => apart(new Go()),
    static fn () => split('4'),
    static fn () => picksOne(1, false),
    static fn () => matchesOne(1, 3),
    static fn () => afterReturn(1),
    static fn () => replacedIn(1),
    static fn () => replacedByKey([]),
    static fn () => endless(1, true),
    static fn () => caughtAway(1),
    static fn () => returnsInTry(1),
    static fn () => returnsInCatch(1),
    static fn () => caughtAs(1),
    static fn () => afterWrites(1),
    static fn () => switchesOut(1, 1),
    static fn () => afterItems(new Go(), [1]),
];
$leaving = [
    static fn () => afterThrowing(1),
    static fn () => afterSometimes(1),
    static fn () => afterText(1, new Text()),
    static fn () => $go->leaves(1),
    static fn () => parses(1),
];
