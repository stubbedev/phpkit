<?php

namespace KeptItems;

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

function appendedSame(): void { $gens = [numbers(), numbers()]; $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($all as $each) { spend($each); } foreach ($gens as $each) { spend($each); } }
function appendedReversed(): void { $gens = [numbers(), numbers()]; $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($gens as $each) { spend($each); } foreach ($all as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $gens */
function appendedGiven(array $gens): void { $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($all as $each) { spend($each); } foreach ($gens as $each) { spend($each); } }
/** @param array<string, \Generator<int, int>> $gens */
function appendedKeyed(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[$k] = $g; } foreach ($all as $each) { spend($each); } foreach ($gens as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $gens */
function lastKept(array $gens): void { $last = null; foreach ($gens as $g) { $last = $g; } if ($last !== null) { spend($last); } foreach ($gens as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $gens */
function appendedAgain(array $gens): void { $all = []; for ($i = 0; $i < 2; $i++) { foreach ($gens as $g) { $all[] = $g; } } foreach ($all as $each) { spend($each); } }
/** @param list<list<\Generator<int, int>>> $rows */
function flattened(array $rows): void { $all = []; foreach ($rows as $row) { foreach ($row as $g) { $all[] = $g; } } foreach ($all as $each) { spend($each); } foreach ($rows as $row) { foreach ($row as $g) { spend($g); } } }
function innerTwice(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 2; $k++) { for ($i = 0; $i < 2; $i++) { spend($all[$i]); } } }
function innerWhile(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 2; $k++) { $i = 0; while ($i < 2) { spend($all[$i]); $i++; } } }
function innerForeach(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 2; $k++) { foreach ([0, 1] as $i) { spend($all[$i]); } } }
function rowTwice(): void { $all = [[numbers()], [numbers()]]; for ($i = 0; $i < 2; $i++) { for ($k = 0; $k < 2; $k++) { for ($j = 0; $j < 1; $j++) { spend($all[$i][$j]); } } } }
function innerThenOther(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 2; $k++) { for ($i = 0; $i < 2; $i++) { spend($all[$i]); } for ($j = 0; $j < 2; $j++) { spend($all[$j]); } } }
function unshifted(): void { $g = numbers(); $all = [numbers()]; array_unshift($all, $g); spend($g); spend($all[0]); }
function unshiftedAfter(): void { $all = [numbers()]; spend($all[0]); array_unshift($all, numbers()); spend($all[1]); }
function unshiftedTwo(): void { $g = numbers(); $h = numbers(); $all = [numbers()]; array_unshift($all, $g, $h); spend($h); spend($all[1]); }
function unshiftedHolder(): void { $g = numbers(); $all = [$g]; array_unshift($all, numbers()); spend($g); spend($all[1]); }
function unshiftedLooped(): void { $g = numbers(); $all = [numbers()]; array_unshift($all, $g); spend($g); foreach ($all as $each) { spend($each); } }
function countedThenHolder(): void { $g = numbers(); $h = numbers(); $all = [$g, $h]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } spend($h); }

function appendedEach(): void { $gens = [numbers(), numbers()]; $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($all as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $gens */
function appendedOnce(array $gens): void { $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($all as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $gens */
function queued(array $gens, bool $now): void { $all = []; foreach ($gens as $g) { if ($now) { spend($g); } else { $all[] = $g; } } foreach ($all as $each) { spend($each); } }
function queuedKnown(bool $now): void { $gens = [numbers(), numbers()]; $all = []; foreach ($gens as $g) { if ($now) { spend($g); } else { $all[] = $g; } } foreach ($all as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $gens */
function queuedSkipped(array $gens, bool $now): void { $all = []; foreach ($gens as $g) { if ($now) { spend($g); continue; } $all[] = $g; } foreach ($all as $each) { spend($each); } }
function outerCounter(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 2; $k++) { for ($i = 0; $i < 2; $i++) { if ($i === 0) { spend($all[$k]); break; } } } }
function outerThenInner(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 2; $k++) { spend($all[$k]); for ($i = 0; $i < 2; $i++) { echo $i; } } }
function nestedCounted(): void { $all = [[numbers(), numbers()], [numbers(), numbers()]]; for ($i = 0; $i < 2; $i++) { for ($j = 0; $j < 2; $j++) { spend($all[$i][$j]); } } }
function rowCounted(): void { $all = [[numbers(), numbers()], [numbers(), numbers()]]; for ($i = 0; $i < 2; $i++) { $row = $all[$i]; for ($j = 0; $j < 2; $j++) { spend($row[$j]); } } }
function madeAnew(): void { for ($k = 0; $k < 2; $k++) { $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } } }
function rowsAnew(): void { $all = [[numbers(), numbers()], [numbers(), numbers()]]; foreach ($all as $row) { for ($j = 0; $j < 2; $j++) { spend($row[$j]); } } }
function sameVariable(): void { $all = [numbers(), numbers()]; $more = [numbers(), numbers()]; foreach ($all as $each) { spend($each); } foreach ($more as $each) { spend($each); } }
function unshiftedOnce(): void { $all = [numbers()]; array_unshift($all, numbers()); spend($all[0]); spend($all[1]); }
function unshiftedOther(): void { $g = numbers(); $all = [numbers()]; array_unshift($all, $g); spend($g); spend($all[1]); }
function unshiftedNew(): void { $all = [numbers()]; spend($all[0]); array_unshift($all, numbers()); spend($all[0]); }
function unshiftedEach(): void { $all = []; for ($i = 0; $i < 3; $i++) { array_unshift($all, numbers()); spend($all[0]); } }
function unshiftedNamed(): void { $all = ['a' => numbers()]; spend($all['a']); array_unshift($all, numbers()); spend($all[0]); }
function reused(): void { $gens = [numbers(), numbers()]; $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($gens as $each) { spend($each); } echo count($all); }
function pickedTwo(): void { $gens = [numbers(), numbers()]; $all = [$gens[0], $gens[1]]; spend($all[0]); spend($gens[1]); }
/** @param array<string, \Generator<int, int>> $gens */
function keyedOnce(array $gens): void { $all = []; foreach ($gens as $k => $g) { $all[$k] = $g; } foreach ($all as $each) { spend($each); } }
function eachCounted(): void { $g = numbers(); $h = numbers(); $all = [$g, $h]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } }
function parted(): void { $gens = [numbers(), numbers()]; $a = []; $b = []; foreach ($gens as $k => $g) { if ($k === 0) { $a[] = $g; } else { $b[] = $g; } } foreach ($a as $x) { spend($x); } foreach ($b as $x) { spend($x); } }
