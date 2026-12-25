<?php

namespace RepeatedGenerators;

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

function appendedTwice(): void { $g = numbers(); $all = []; $all[] = $g; $all[] = $g; foreach ($all as $each) { spend($each); } }
function appendedInLoop(): void { $g = numbers(); $all = []; for ($i = 0; $i < 2; $i++) { $all[] = $g; } foreach ($all as $each) { spend($each); } }
function secondLoop(): void { $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } for ($i = 0; $i < 2; $i++) { spend($all[$i]); } }
function otherCounter(): void { $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } for ($j = 0; $j < 2; $j++) { spend($all[$j]); } }
function secondWhile(): void { $all = [numbers(), numbers()]; $i = 0; while ($i < 2) { spend($all[$i]); $i++; } $i = 0; while ($i < 2) { spend($all[$i]); $i++; } }
function forThenForeach(): void { $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } foreach ($all as $each) { spend($each); } }
function foreachThenFor(): void { $all = [numbers(), numbers()]; foreach ($all as $each) { spend($each); } for ($i = 0; $i < 2; $i++) { spend($all[$i]); } }
function nestedAgain(): void { $all = [[numbers()]]; spend($all[0][0]); spend($all[0][0]); }
function nestedLoops(): void { $all = [[numbers()], [numbers()]]; foreach ($all as $row) { foreach ($row as $each) { spend($each); } } foreach ($all as $row) { foreach ($row as $each) { spend($each); } } }
function nestedHolder(): void { $g = numbers(); $all = [[$g]]; spend($g); spend($all[0][0]); }
function nestedHolderFirst(): void { $g = numbers(); $all = [[$g]]; spend($all[0][0]); spend($g); }
function nestedRow(): void { $g = numbers(); $row = [$g]; $all = [$row]; foreach ($all as $each) { spend($each[0]); } spend($g); }
function nestedAppended(): void { $g = numbers(); $all = []; $all['a'][] = $g; spend($g); spend($all['a'][0]); }
function nestedTaken(): void { $all = [[numbers()]]; $row = $all[0]; spend($row[0]); spend($all[0][0]); }
function reversed(): void { $all = [numbers(), numbers()]; $back = array_reverse($all); foreach ($all as $each) { spend($each); } foreach ($back as $each) { spend($each); } }
function reversedHolder(): void { $g = numbers(); $back = array_reverse([$g, numbers()]); spend($g); foreach ($back as $each) { spend($each); } }
function merged(): void { $g = numbers(); $all = array_merge([$g], [numbers()]); spend($g); spend($all[0]); }
function mergedTwice(): void { $g = numbers(); $all = array_merge([$g], [$g]); foreach ($all as $each) { spend($each); } }
function valuesOf(): void { $all = ['a' => numbers()]; $list = array_values($all); spend($list[0]); spend($all['a']); }
function sliced(): void { $all = [numbers(), numbers()]; $some = array_slice($all, 0, 1); spend($some[0]); spend($all[0]); }
function spread(): void { $g = numbers(); $all = [...[$g], numbers()]; spend($g); spend($all[0]); }
function popped(): void { $g = numbers(); $all = [$g]; $last = array_pop($all); spend($last); spend($g); }
function filled(): void { $all = array_fill(0, 2, numbers()); foreach ($all as $each) { spend($each); } }
function added(): void { $g = numbers(); $all = [$g] + [1 => numbers()]; spend($g); spend($all[0]); }
function pushed(): void { $g = numbers(); $all = []; array_push($all, $g, $g); foreach ($all as $each) { spend($each); } }
function filledSeparately(): void { $all = array_fill(0, 2, numbers()); spend($all[0]); spend($all[1]); }
function filledWithHeld(): void { $g = numbers(); $all = array_fill(0, 1, $g); spend($g); spend($all[0]); }
function mixedDepthsAgain(): void { $g = numbers(); $h = numbers(); $all = [$g, [$h]]; spend($h); foreach ($all[1] as $each) { spend($each); } }
function threeDeep(): void { $g = numbers(); $all = [[[$g]]]; foreach ($all as $x) { foreach ($x as $y) { foreach ($y as $z) { spend($z); } } } spend($g); }
function filteredAgain(): void { $all = [numbers(), null]; foreach (array_filter($all) as $each) { spend($each); } foreach (array_filter($all) as $each) { spend($each); } }

function appendedOther(): void { $all = []; $all[] = numbers(); $all[] = numbers(); foreach ($all as $each) { spend($each); } }
function appendedNew(): void { $all = []; for ($i = 0; $i < 2; $i++) { $all[] = numbers(); } foreach ($all as $each) { spend($each); } }
function appendedAnew(): void { $all = []; for ($i = 0; $i < 2; $i++) { $g = numbers(); $all[] = $g; } foreach ($all as $each) { spend($each); } }
function refilled(): void { $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } }
function otherLoops(): void { $all = [numbers(), numbers()]; $more = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } for ($i = 0; $i < 2; $i++) { spend($more[$i]); } }
function nestedOnce(): void { $all = [[numbers()], [numbers()]]; foreach ($all as $row) { foreach ($row as $each) { spend($each); } } }
function nestedOthers(): void { $all = [[numbers()], [numbers()]]; spend($all[0][0]); spend($all[1][0]); }
function nestedCounted(): void { $all = [[numbers(), numbers()], [numbers(), numbers()]]; for ($i = 0; $i < 2; $i++) { for ($j = 0; $j < 2; $j++) { spend($all[$i][$j]); } } }
function reversedOnly(): void { $all = [numbers(), numbers()]; $back = array_reverse($all); foreach ($back as $each) { spend($each); } }
function mergedOnce(): void { $all = array_merge([numbers()], [numbers()]); foreach ($all as $each) { spend($each); } }
function valuesOnce(): void { $list = array_values(['a' => numbers()]); spend($list[0]); }
function keysOnly(): void { $all = [numbers()]; spend($all[0]); $keys = array_keys($all); foreach ($keys as $key) { echo $key; } echo count($all); }
function poppedEach(): void { $all = [numbers(), numbers()]; while ($all !== []) { $last = array_pop($all); spend($last); } }
function shiftedEach(): void { $all = [numbers(), numbers()]; while (($first = array_shift($all)) !== null) { spend($first); } }
function appendedEach(): void { $gens = [numbers(), numbers()]; $all = []; foreach ($gens as $g) { $all[] = $g; } foreach ($all as $each) { spend($each); } }
function currentEach(): void { $all = [numbers(), numbers()]; while (($g = current($all)) !== false) { spend($g); next($all); } }
function mixedDepths(): void { $g = numbers(); $h = numbers(); $all = [$g, [$h]]; spend($g); foreach ($all[1] as $each) { spend($each); } }
function threeDeepOnce(): void { $all = [[[numbers()], [numbers()]]]; foreach ($all as $x) { foreach ($x as $y) { foreach ($y as $z) { spend($z); } } } }
function innerCounted(): void { $all = [numbers(), numbers()]; for ($k = 0; $k < 1; $k++) { for ($i = 0; $i < 2; $i++) { spend($all[$i]); } } }
function pushedNew(): void { $all = []; array_push($all, numbers()); array_push($all, numbers()); foreach ($all as $each) { spend($each); } }
function replacedRow(): void { $all = [[numbers()]]; spend($all[0][0]); $all[0] = [numbers()]; spend($all[0][0]); }
function filteredOnce(): void { $all = array_filter([numbers(), null]); foreach ($all as $each) { spend($each); } }
function resetTwice(): void { $all = [numbers(), numbers()]; spend(reset($all)); spend(end($all)); }

function chosenArray(bool $c): void { $a = [numbers()]; $b = [numbers()]; $all = $c ? $a : $b; spend($b[0]); foreach ($all as $each) { spend($each); } }
function chosenItem(bool $c): void { $a = [numbers()]; $b = [numbers()]; $all = $c ? $a : $b; spend($b[0]); spend($all[0]); }
/** @param list<\Generator<int, int>> $b */
function given(array $b): void { $all = array_reverse($b); spend($b[0]); foreach ($all as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $b */
function givenOnce(array $b): void { $all = array_reverse($b); foreach ($all as $each) { spend($each); } }
/** @param list<\Generator<int, int>> $b */
function givenThenAgain(array $b): void { givenOnce($b); givenOnce($b); }
/** @param array<string, list<\Generator<int, int>>> $b */
function givenDeep(array $b): void { foreach ($b as $x) { givenOnce($x); } }
/** @param array<string, list<\Generator<int, int>>> $b */
function givenDeepAgain(array $b): void { givenDeep($b); givenDeep($b); }
/** @param array<string, list<\Generator<int, int>>> $b */
function counted(array $b): int { $n = 0; foreach ($b as $x) { $n += count($x); foreach ($x as $k => $g) { echo $k, get_class($g); } } return $n; }
/** @param array<string, list<\Generator<int, int>>> $b */
function countedAgain(array $b): void { counted($b); givenDeep($b); counted($b); }
/** @param list<\Generator<int, int>> $b */
function firstOnly(array $b): void { foreach ($b as $x) { spend($x); break; } }
