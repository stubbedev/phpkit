<?php

namespace Undeclared\LoopedReferences;

function append(array &$items, $item): int
{
    $items[] = $item;

    return count($items);
}

function grownByCall()
{
    $items = [1, 2];
    foreach ($items as &$item) {
        $seen = $item;
        if ($item === 1) {
            append($items, 'a');
        }
    }
    unset($item);

    return [$items, $seen];
}

function grownByName(int $first, string $second)
{
    $items = [$first, $second];
    foreach ($items as $key => &$item) {
        $seen = [$key, $item];
        $items[-3] = [];
    }

    return [$items, $item, $seen];
}

function replacedOnTheWay()
{
    $items = ['a' => 1, 'k' => 'v'];
    foreach ($items as &$item) {
        $items = [...$items, 0.5];
        if (count($items) > 9) {
            break;
        }
    }

    return $items;
}

function grownThroughAnother()
{
    $items = [1, 2];
    $all = &$items;
    foreach ($items as &$item) {
        $seen = $item;
        if (count($all) < 4) {
            $all[] = 'a';
        }
        $items[2] .= 'b';
    }

    return [$items, $seen];
}

function writtenByTheNextRound()
{
    $items = ['a' => 1];
    foreach ([1, 2] as $value) {
        $value = &$items['b'];
    }

    return $items;
}

function writtenByTheOuterLoop()
{
    $items = [[1, 2]];
    foreach ([1, 'x'] as $item) {
        $taken = $item;
        foreach ($items as &$item) {
            $inner = $item;
        }
    }

    return [$items, $item, $taken, $inner];
}

function writtenByALaterLoop()
{
    $items = [1, 2, 3];
    foreach ($items as &$item) {
        $item *= 2;
    }
    foreach ([7, 'last'] as $item) {
        $seen = $items;
    }

    return [$items, $item, $seen];
}

function writtenAfterwards(int $first, string $second)
{
    $items = [$first, $second];
    foreach ($items as &$item) {
        $seen = $item;
    }
    $items[1] = 'abc';
    $item = 1.5;

    return [$items, $seen];
}

function writtenByALoopWithin(int $first, string $second)
{
    $items = [$first, $second];
    foreach ($items as &$item) {
        $before = $items;
        foreach ($items as $item) {
            $inner = $items;
        }
    }

    return [$items, $before, $inner];
}

function eitherOfTheItems(int $first, string $second, bool $last)
{
    $items = [$first, $second];
    $item = &$items[$last ? 1 : 0];
    $before = $item;
    $item = $last ? 5 : 'x';

    return [$items, $before];
}

function eachToText()
{
    $items = [1, 2, 3];
    foreach ($items as &$item) {
        $before = $item;
        $item = 'text ' . $item;
    }
    unset($item);
    $first = $items[0];

    return [$items, $before, $first];
}

function eachWithTheOneBefore()
{
    $items = [1, 2, 3];
    foreach ($items as $key => &$item) {
        if (isset($items[$key - 1])) {
            $item = 'text';
        }
    }

    return $items;
}

function eachNamed()
{
    $rows = [['id' => 1], ['id' => 2]];
    foreach ($rows as $key => &$row) {
        $row['name'] = 'row ' . $row['id'];
        $row['at'] = $key;
    }
    unset($row);
    $names = array_column($rows, 'name');

    return [$rows, $names];
}

function eachInPlaceOfAll()
{
    $items = ['a' => 1, 'b' => 'x'];
    $kept = [];
    foreach ($items as $key => &$items) {
        $kept['$' . $key] = &$items;
    }
    unset($items);

    return $kept;
}

function eachWithOneMade()
{
    $items = [1, 2, 3];
    foreach ($items as &$item) {
        $seen = $item;
        $made = &$items['made'];
    }

    return [$seen, $item];
}

function assignedFromEither(int $count, string $text)
{
    $items = [$count, $text];
    foreach ($items as &$item) {
        $count++;
    }
    $items[1] = 'abc';
    $item = $text ?: 'none';

    return $items;
}
