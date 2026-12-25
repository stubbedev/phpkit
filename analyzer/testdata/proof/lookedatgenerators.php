<?php

namespace LookedAtGenerators;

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

/** @param \Generator<int, int> $g */
function named(\Generator $g): string
{
    return get_class($g);
}

/** @param \Generator<int, int> $g */
function drained(\Generator $g): int
{
    return iterator_count($g);
}

function mappedOnly(): void { $all = [numbers(), numbers()]; echo implode(',', array_map(fn (\Generator $g): string => get_class($g), $all)); foreach ($all as $g) { spend($g); } }
function mappedByClosure(): void { $all = [numbers(), numbers()]; echo implode(',', array_map(function (\Generator $g): string { return get_class($g); }, $all)); foreach ($all as $g) { spend($g); } }
function mappedByName(): void { $all = [numbers(), numbers()]; echo implode(',', array_map(named(...), $all)); foreach ($all as $g) { spend($g); } }
function mappedByString(): void { $all = [numbers(), numbers()]; echo implode(',', array_map('LookedAtGenerators\named', $all)); foreach ($all as $g) { spend($g); } }
function filtered(): void { $all = [numbers(), numbers()]; echo count(array_filter($all, fn (\Generator $g): bool => $g instanceof \Iterator)); foreach ($all as $g) { spend($g); } }
function sorted(): void { $all = [numbers(), numbers()]; usort($all, fn (\Generator $a, \Generator $b): int => spl_object_id($a) <=> spl_object_id($b)); foreach ($all as $g) { spend($g); } }
function calledOnly(): void { $g = numbers(); echo call_user_func(named(...), $g); spend($g); }
function calledNow(): void { $g = numbers(); (function () use ($g): void { foreach ($g as $x) { echo $x; } })(); }
function arrowNow(): void { $g = numbers(); echo (fn (): int => iterator_count($g))(); }
function calledNowArgument(): void { $g = numbers(); (function (\Generator $g): void { foreach ($g as $x) { echo $x; } })($g); }

function mappedAndSpent(): void { $all = [numbers(), numbers()]; echo implode(',', array_map(fn (\Generator $g): int => iterator_count($g), $all)); foreach ($all as $g) { spend($g); } }
function mappedAndSpentByClosure(): void { $all = [numbers(), numbers()]; echo implode(',', array_map(function (\Generator $g): int { return iterator_count($g); }, $all)); foreach ($all as $g) { spend($g); } }
function mappedAndSpentByName(): void { $all = [numbers(), numbers()]; echo implode(',', array_map(drained(...), $all)); foreach ($all as $g) { spend($g); } }
function calledAndSpent(): void { $g = numbers(); echo call_user_func(drained(...), $g); spend($g); }
function calledNowAndAgain(): void { $g = numbers(); (function () use ($g): void { foreach ($g as $x) { echo $x; } })(); spend($g); }
function arrowNowAndAgain(): void { $g = numbers(); echo (fn (): int => iterator_count($g))(); spend($g); }
function calledTwice(): void { $g = numbers(); $f = function () use ($g): void { foreach ($g as $x) { echo $x; } }; $f(); $f(); }
function calledNowInLoop(): void { $g = numbers(); for ($i = 0; $i < 2; $i++) { (function () use ($g): void { foreach ($g as $x) { echo $x; } })(); } }
function calledNowArgumentAgain(): void { $g = numbers(); (function (\Generator $g): void { foreach ($g as $x) { echo $x; } })($g); spend($g); }
function mappedSame(): void { $all = [numbers()]; $same = array_map(fn (\Generator $g): \Generator => $g, $all); foreach ($same as $g) { spend($g); } foreach ($all as $g) { spend($g); } }
function mappedSameByClosure(): void { $all = [numbers()]; $same = array_map(function (\Generator $g): \Generator { return $g; }, $all); foreach ($same as $g) { spend($g); } foreach ($all as $g) { spend($g); } }
function mappedInner(): void { $all = [numbers()]; $n = 0; array_walk($all, function (\Generator $g) use (&$n): void { foreach ($g as $x) { $n += $x; } }); foreach ($all as $g) { spend($g); } echo $n; }
function heldCallback(): void { $all = [numbers()]; $f = fn (\Generator $g): string => get_class($g); echo implode(',', array_map($f, $all)); foreach ($all as $g) { spend($g); } }
