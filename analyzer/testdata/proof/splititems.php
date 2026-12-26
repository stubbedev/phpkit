<?php

namespace SplitItems;

/** @return \Generator<int, int> */
function numbers(): \Generator
{
    yield 1;
}

/** @param iterable<int> $items */
function spend(iterable $items): void
{
    foreach ($items as $item) {
        echo $item;
    }
}

/** @param array<int, \Generator<int, int>> $gens */
function split(array $gens): void { $a = []; $b = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $g; } else { $b[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitMatch(array $gens): void { $a = []; $b = []; $c = []; foreach ($gens as $k => $g) { switch ($k) { case 0: $a[] = $g; break; case 1: $b[] = $g; break; default: $c[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } foreach ($c as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitTernary(array $gens): void { $a = []; $b = []; foreach ($gens as $k => $g) { $k === 0 ? $a[] = $g : $b[] = $g; } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitPush(array $gens): void { $a = []; $b = []; foreach ($gens as $k => $g) { if ($k === 0) { array_push($a, $g); } else { array_unshift($b, $g); } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitVars(array $gens): void { $first = null; $rest = []; foreach ($gens as $g) { if ($first === null) { $first = $g; } else { $rest[] = $g; } } if ($first !== null) { spend($first); } foreach ($rest as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitFor(array $gens): void { $a = []; $b = []; for ($i = 0; $i < count($gens); $i++) { $g = $gens[$i]; if ($i === 0) { $a[] = $g; } else { $b[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitNested(array $gens): void { $all = ['a' => [], 'b' => []]; foreach ($gens as $k => $g) { if ($k === 0) { $all['a'][] = $g; } else { $all['b'][] = $g; } } foreach ($all['a'] as $x) { spend($x); } foreach ($all['b'] as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function splitWhile(array $gens): void { $a = []; $b = []; while ($gens !== []) { $g = array_shift($gens); if (count($gens) % 2 === 0) { $a[] = $g; } else { $b[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function bothAppended(array $gens): void { $a = []; $b = []; foreach ($gens as $g) { $a[] = $g; $b[] = $g; } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function partAndWhole(array $gens): void { $a = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function copied(array $gens): void { $a = $gens; $b = $a; foreach ($b as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function twoLoops(array $gens): void { $a = []; $b = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $g; } } foreach ($gens as $k => $g) { if ($k !== 0) { $b[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function skipped(array $gens): void { $a = []; $b = []; foreach ($gens as $g) { $a[] = $g; break; } foreach ($gens as $k => $g) { if ($k === 0) { continue; } $b[] = $g; } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function shifted(array $gens): void { $first = array_shift($gens); if ($first === null) { return; } spend($first); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function lastAgain(array $gens): void { $a = []; $b = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $g; } else { $b[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function sliced(array $gens): void { $a = array_slice($gens, 0, 1); $b = array_slice($gens, 1); foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function chunked(array $gens): void { [$a, $b] = array_chunk($gens, 2); foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function slicesWalked(array $gens): void { foreach (array_slice($gens, 0, 1) as $x) { spend($x); } foreach (array_slice($gens, 1) as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function sliceThenWhole(array $gens): void { foreach (array_slice($gens, 0, 1) as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function chosenEither(array $gens, bool $c): void { $a = $c ? $gens : []; $b = $c ? [] : $gens; foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function chosenThenWhole(array $gens, bool $c): void { $a = $c ? $gens : []; foreach ($a as $x) { spend($x); } foreach ($gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function chosenOtherwise(array $gens, bool $c): void { $a = $c ? $gens : []; foreach ($a as $x) { spend($x); } foreach ($c ? [] : $gens as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function sliceCopied(array $gens): void { $a = array_values(array_slice($gens, 0, 1)); foreach ($a as $x) { spend($x); } foreach (array_slice($gens, 1) as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function wholeThenSlice(array $gens): void { $a = array_values($gens); foreach ($a as $x) { spend($x); } foreach (array_slice($gens, 1) as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function partsWalked(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } foreach ($gens as $k => $g) { if ($k !== 0) { spend($g); } } }
/** @param array<int, \Generator<int, int>> $gens */
function partThenWhole(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function partThenItem(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } spend($gens[1]); }
/** @param array<int, \Generator<int, int>> $gens */
function partUnset(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } unset($gens[0]); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function firstShifted(array $gens): void { foreach ($gens as $g) { spend($g); break; } array_shift($gens); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function restThenFirst(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { continue; } spend($g); } foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } }
/** @param array<int, \Generator<int, int>> $gens */
function firstOf(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } }
/** @param array<int, \Generator<int, int>> $gens */
function restOf(array $gens): void { foreach ($gens as $k => $g) { if ($k !== 0) { spend($g); } } }
/** @param array<int, \Generator<int, int>> $gens */
function allOf(array $gens): void { foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function partsGiven(array $gens): void { firstOf($gens); restOf($gens); }
/** @param array<int, \Generator<int, int>> $gens */
function partThenAllGiven(array $gens): void { firstOf($gens); allOf($gens); }
/** @param array<int, \Generator<int, int>> $gens */
function allGivenTwice(array $gens): void { allOf($gens); allOf($gens); }
/** @param array<int, \Generator<int, int>> $gens */
function allThenPartGiven(array $gens): void { allOf($gens); restOf($gens); }
/** @param array<int, \Generator<int, int>> $gens */
function mergedThenSliced(array $gens): void { $a = [numbers()]; $all = array_merge($a, $gens); foreach ($a as $x) { spend($x); } foreach (array_slice($all, 1) as $x) { spend($x); } }
/** @param array<int, \Generator<int, int>> $gens */
function replacedWhileWalked(array $gens): void { foreach ($gens as $k => $g) { spend($g); $gens[$k] = numbers(); } foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function unsetWhileWalked(array $gens): void { foreach ($gens as $k => $g) { spend($g); unset($gens[$k]); } foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function shiftedWhileWalked(array $gens): void { foreach ($gens as $g) { spend($g); array_shift($gens); } foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function appendedAfterwards(array $gens): void { foreach ($gens as $g) { spend($g); } $gens[] = numbers(); foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function splicedWhileWalked(array $gens): void { foreach ($gens as $g) { spend($g); array_splice($gens, 0, 1); } foreach ($gens as $g) { spend($g); } }
/** @param array<int, \Generator<int, int>> $gens */
function partSplicedOff(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } array_splice($gens, 0, 1); foreach ($gens as $g) { spend($g); } }
function literalPartsGiven(): void { $gens = [numbers(), numbers()]; firstOf($gens); foreach ($gens as $k => $g) { if ($k === 1) { spend($g); } } }
function literalPartThenWhole(): void { $gens = [numbers(), numbers()]; firstOf($gens); foreach ($gens as $k => $g) { spend($g); } }
function sameTwiceWalkedOnce(): void { $g = numbers(); $all = [$g, $g]; foreach ($all as $k => $x) { if ($k === 0) { spend($x); } } }
function sameTwiceWalked(): void { $g = numbers(); $all = [$g, $g]; foreach ($all as $x) { spend($x); } }
function literalParts(): void { $gens = [numbers(), numbers()]; foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } foreach ($gens as $k => $g) { if ($k === 1) { spend($g); } } }
function literalPartThenAll(): void { $gens = [numbers(), numbers()]; foreach ($gens as $k => $g) { if ($k === 0) { spend($g); } } foreach ($gens as $k => $g) { spend($g); } }
function literalOthers(): void { $gens = ['a' => numbers(), 'b' => numbers()]; spend($gens['a']); foreach ($gens as $k => $g) { if ($k !== 'a') { spend($g); } } }
function literalMaybeAgain(bool $c): void { $g = numbers(); $all = [$g]; spend($g); foreach ($all as $k => $x) { if ($c) { spend($x); } } }
function literalOneSpent(bool $c): void { $g = numbers(); $all = [$g, numbers()]; spend($g); foreach ($all as $k => $x) { spend($x); } }
/** @param array<int, array<int, \Generator<int, int>>> $rows */
function rowsParted(array $rows): void { foreach ($rows as $row) { foreach ($row as $k => $g) { if ($k === 0) { spend($g); } } } foreach ($rows as $row) { foreach ($row as $k => $g) { if ($k !== 0) { spend($g); } } } }
/** @param array<int, array<int, \Generator<int, int>>> $rows */
function rowsPartedThenWhole(array $rows): void { foreach ($rows as $row) { foreach ($row as $k => $g) { if ($k === 0) { spend($g); } } } foreach ($rows as $row) { foreach ($row as $g) { spend($g); } } }
/** @param array<int, array<int, \Generator<int, int>>> $rows */
function rowsWalkedTwice(array $rows): void { foreach ($rows as $row) { foreach ($row as $g) { spend($g); } } foreach ($rows as $row) { foreach ($row as $g) { spend($g); } } }
/** @param array<int, array<int, \Generator<int, int>>> $rows */
function rowsSplit(array $rows): void { $a = []; $b = []; foreach ($rows as $row) { foreach ($row as $k => $g) { if ($k === 0) { $a[] = $g; } else { $b[] = $g; } } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }

final class Sorter
{
    /** @var list<\Generator<int, int>> */
    private array $a = [];
    /** @var list<\Generator<int, int>> */
    private array $b = [];

    /** @param array<int, \Generator<int, int>> $gens */
    public function run(array $gens): void { foreach ($gens as $k => $g) { if ($k === 0) { $this->a[] = $g; } else { $this->b[] = $g; } } foreach ($this->a as $x) { spend($x); } foreach ($this->b as $x) { spend($x); } }
}
