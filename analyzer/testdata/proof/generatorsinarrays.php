<?php

namespace GeneratorsInArrays;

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

function computedFirst(int $i): void { $all = [numbers(), numbers()]; if (isset($all[$i])) { spend($all[$i]); } spend($all[0]); }
function computedLast(int $i): void { $all = [numbers(), numbers()]; spend($all[0]); if (isset($all[$i])) { spend($all[$i]); } }
function calculated(int $i): void { $all = [numbers(), numbers()]; spend($all[$i % 2 === 0 ? 0 : 1]); spend($all[0]); }
function itemFirst(): void { $g = numbers(); $all = [$g]; spend($all[0]); spend($g); }
function itemLast(): void { $g = numbers(); $all = [$g]; spend($g); spend($all[0]); }
function namedItem(): void { $g = numbers(); $all = ['a' => $g]; spend($all["a"]); spend($g); }
function appended(): void { $g = numbers(); $all = []; $all[] = $g; spend($all[0]); spend($g); }
function copied(): void { $all = [numbers()]; $same = $all; spend($same[0]); spend($all[0]); }
function takenOut(): void { $all = [numbers()]; $g = $all[0]; spend($g); spend($all[0]); }
function destructured(): void { $g = numbers(); [$a, $b] = [$g, 1]; spend($a); spend($g); echo $b; }
function destructuredItem(): void { $all = [numbers(), numbers()]; [$a, $b] = $all; spend($a); spend($b); spend($all[1]); }
function listedTwice(): void { $g = numbers(); foreach ([$g, $g] as $each) { spend($each); } }
function heldTwice(): void { $g = numbers(); $all = [$g, $g]; foreach ($all as $each) { spend($each); } }
function twoItems(): void { $g = numbers(); $all = [$g, $g]; spend($all[0]); spend($all[1]); }
function extended(): void { $all = [numbers()]; spend($all[0]); $all[] = numbers(); spend($all[0]); }
function spentBefore(): void { $g = numbers(); spend($g); foreach ([$g] as $each) { spend($each); } }
function chosen(bool $first): void { $g = numbers(); $h = numbers(); spend($first ? $g : $h); spend($g); }

function eachOnce(): void { $all = [numbers(), numbers()]; spend($all[0]); spend($all[1]); }
function looped(): void { $all = [numbers(), numbers()]; for ($i = 0; $i < 2; $i++) { spend($all[$i]); } }
function replacedItem(): void { $all = [numbers()]; spend($all[0]); $all[0] = numbers(); spend($all[0]); }
function copiedOther(): void { $all = [numbers(), numbers()]; $same = $all; spend($same[0]); spend($all[1]); }
function bothOnce(): void { $g = numbers(); $h = numbers(); $all = [$g, $h]; spend($all[0]); spend($h); }
function destructuredOnce(): void { [$a, $b] = [numbers(), numbers()]; spend($a); spend($b); }
function eachListed(): void { $g = numbers(); $h = numbers(); foreach ([$g, $h] as $each) { spend($each); } }
function onlyNamed(): void { $g = numbers(); foreach ([$g, $g] as $each) { echo get_class($each); } }
function grown(): void { $all = [numbers()]; $g = numbers(); $all[] = $g; foreach ($all as $each) { spend($each); } }
