<?php

namespace ObjectShapeWrites;

class Declares
{
    /** @var list<int> */
    public array $list = [];
}

class Sets
{
    public function __set(string $name, mixed $value): void
    {
    }
}

interface Marker
{
}

function fill(int &$number): void
{
    $number = 1;
}

/** @param object{tags: array<string, int>, deep: array<string, array<int, int>>, n: int, list: list<int>, text: string, inner: object{list: list<int>}} $shape */
function written(object $shape): void
{
    $shape->tags['a'] = 1;
    $shape->deep['a'][1] = 1;
    $shape->list[] = 1;
    $shape->text[0] = 'a';
    $shape->inner->list[] = 1;
    $shape->tags['a']++;
    $shape->n++;
    $shape->tags['a'] += 1;
    $shape->tags['a'] ??= 1;
    ['a' => $shape->tags['b']] = ['a' => 1];
    unset($shape->tags['a']);
    sort($shape->list);
    fill($shape->n);
    fill($shape->list[0]);
}

/** @param object{tags: array<string, int>, list: list<int>, storage: \ArrayObject<int, int>, made: \DateTime} $shape */
function kept(object $shape): int
{
    $tags = $shape->tags;
    $tags['a'] = 1;
    $shape->storage[1] = 1;
    unset($shape->storage[1]);
    $shape->made->modify('+1 day');

    return end($shape->list) + reset($shape->list) + count($tags) + ($shape->tags['a'] ?? 0);
}

/**
 * @param object{list: list<int>}&\stdClass $standard
 * @param object{list: list<int>}&Declares $declares
 * @param object{list: list<int>}&Sets $sets
 * @param object{list: list<int>}&Marker $marker
 * @param object{list: list<int>}|object{list: list<int>, more: int} $either
 * @param object{list: list<int>}|null $nullable
 * @param object{list?: list<int>} $optional
 */
function parts(object $standard, object $declares, object $sets, object $marker, object $either, ?object $nullable, object $optional): void
{
    $standard->list[] = 1;
    $standard->list = [];
    $declares->list[] = 1;
    $declares->list = [];
    $sets->list[] = 1;
    $sets->list = [];
    $marker->list[] = 1;
    $marker->list = [];
    $either->list[] = 1;
    $either->list = [];
    $nullable->list[] = 1;
    $nullable->list = [];
    $optional->list[] = 1;
}
