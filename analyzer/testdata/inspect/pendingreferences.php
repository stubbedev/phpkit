<?php

namespace Inspect\PendingReferences;

final class Box
{
    public mixed $value = 1;
    public ?Box $inner = null;
    /** @var array<string, int|string> */
    public array $items = [];
    public static mixed $shared = null;
}

function replacedObject(Box $box, Box $other): array
{
    $box->value = 'old';
    $value = &$box->value;
    $box = $other;

    return [$value, $box->value];
}

function replacedInner(Box $box, Box $other): array
{
    $box->inner = new Box();
    $box->inner->value = 'old';
    $value = &$box->inner->value;
    $box->inner = $other;

    return [$value, $box->inner->value];
}

function otherKeys(Box $box): array
{
    $box->items = ['a' => 1, 'b' => 2, 'c' => 3];
    $a = &$box->items['a'];
    $b = &$box->items['b'];
    $box->items['b'] = 'two';
    $a = 'one';
    $box->items['c'] = 'three';

    return [$a, $b, $box->items];
}

/** @param 'a'|'z' $key */
function anyKey(string $key): array
{
    $items = ['a' => 1, 'b' => 2];
    $some = &$items[$key];
    $b = &$items['b'];
    $items['a'] = 'one';
    $some = 'any';

    return [$b, $items];
}

function sortedAfterwards(): array
{
    $items = ['a' => 3, 'b' => 2, 'c' => 'x'];
    $a = &$items['a'];
    $items['b'] = 1;
    sort($items);
    $a = 'changed';

    return $items;
}

function shiftedAfterwards(): array
{
    $items = [1, 'two', 3.0];
    $first = &$items[0];
    $items[1] = 'zwei';
    array_shift($items);
    $first = null;

    return $items;
}

function whole(Box $box): array
{
    $box->items = ['a' => 1];
    $items = &$box->items;
    $a = &$box->items['a'];
    $items['b'] = 'two';
    $a = 'one';

    return [$items, $box->items];
}

function maybeWhole(bool $flag): array
{
    $items = ['a' => 1];
    $other = [];
    if ($flag) {
        $other = &$items;
    }
    $items['b'] = 2;

    return [$other, $items];
}

function twice(Box $box): array
{
    $one = &$box->value;
    $two = &$box->value;
    $one = 'by one';
    $seen = $two;
    $two = 2;

    return [$seen, $one, $box->value];
}

function shared(): array
{
    Box::$shared = 1;
    $value = &Box::$shared;
    Box::$shared = 'two';
    $seen = $value;
    $value = 3.0;

    return [$seen, Box::$shared];
}

function removed(): array
{
    $items = ['a' => 1, 'b' => 2, 'c' => 3];
    $a = &$items['a'];
    $c = &$items['c'];
    unset($items['b']);
    $c = 'three';
    unset($items['a']);
    $a = 'one';

    return [$items, $a, $c];
}

/** @param array{a: int, b: int} $items */
function documented(array $items): array
{
    $a = &$items['a'];
    $items['b'] = 'two';
    $a = 1.5;

    return [$items, $a];
}

function branches(Box $box, bool $flag): array
{
    $box->items = ['a' => 1, 'b' => 2];
    $a = &$box->items['a'];
    if ($flag) {
        $box->items['a'] = 'one';
    } else {
        $box->items['b'] = 'two';
    }
    $seen = $a;
    $a = 5;

    return [$seen, $box->items];
}

function oneOfTwo(bool $flag): array
{
    $items = ['a' => 1, 'b' => 2, 'c' => 3];
    $some = &$items[$flag ? 'a' : 'b'];
    $items['c'] = 'three';
    $items['a'] = 'one';
    $seen = $some;

    return [$seen, $items];
}

function shiftedBack(): array
{
    $items = [1, 1];
    $first = &$items[0];
    $items[2] = 1;
    array_shift($items);
    $first = null;

    return $items;
}

/** @param 1 $one */
function moreCertain(int $one): int
{
    $items = ['a' => $one, 'b' => 2];
    $a = &$items['a'];
    $items['b'] = 3;
    $items['a'] = 1;
    if ($a === 1) {
        return 1;
    }

    return 2;
}

function removedByName(string $key): array
{
    $items = ['a' => 1, 'b' => 2, 'c' => 3];
    $a = &$items['a'];
    $b = &$items['b'];
    unset($items[$key]);
    $b = 'two';
    $a = 'one';

    return [$items, $a, $b];
}

function assignedThenGrown(Box $box, array &$items): array
{
    $box->value = &$items;
    $box->value['a'] = 1;

    return [$items, $box->value];
}

function reboundMaybe(bool $flag): array
{
    $first = 1;
    $second = 2;
    $some = 0;
    if ($flag) {
        $some = &$first;
    }
    $first = &$second;
    $first = 'one';

    return [$some, $second];
}

function reboundProperty(Box $box): array
{
    $other = 2;
    $box->value = 1;
    $value = &$box->value;
    $box->value = &$other;
    $other = 'two';

    return [$value, $box->value];
}

class Part
{
    /** @var int|string */
    public $size = 1;
}

final class NamedPart extends Part
{
    /** @var string */
    public $size = 'small';
}

final class Holder
{
    public ?Part $part = null;
}

function narrowedHolder(Holder $holder): array
{
    if ($holder->part === null) {
        return [];
    }
    $size = &$holder->part->size;
    if ($holder->part instanceof NamedPart) {
        return [$size, $holder->part->size];
    }

    return [$size];
}

function replacedOnOneBranch(Holder $holder, Part $part, bool $flag): array
{
    $holder->part = new Part();
    $size = &$holder->part->size;
    if ($flag) {
        $holder->part = $part;
    }
    $size = 'large';

    return [$size, $holder->part->size];
}

function changed(Holder $holder): void
{
    $holder->part = random_int(0, 1) === 1 ? new Part() : new NamedPart();
}

function narrowedAfterCall(Holder $holder): array
{
    $holder->part = new Part();
    $size = &$holder->part->size;
    changed($holder);
    if ($holder->part instanceof NamedPart) {
        return [$size, $holder->part->size];
    }

    return [$size];
}

function clearedOnTheWay(Holder $holder, NamedPart $part): array
{
    $holder->part = new Part();
    $size = &$holder->part->size;
    changed($holder);
    $holder->part = $part;

    return [$size, $holder->part->size];
}

class Statement
{
    public $statements;
}

final class Block extends Statement
{
}

function gathered(array $all): array
{
    $result = [];
    $target = &$result;
    foreach ($all as $each) {
        if ($each instanceof Block) {
            if ($each->statements === null) {
                $each->statements = [];
                $target = &$each->statements;
                $result[] = $each;
            } else {
                $result[] = $each;
                $target = &$result;
            }
        } elseif ($each instanceof Statement) {
            $result[] = $each;
        } else {
            $target[] = $each;
        }
    }

    return $result;
}

class Adaptation
{
    public ?string $trait = null;
}

final class Precedence extends Adaptation
{
    /** @var list<int> */
    public $instead = [1];
}

/** @param non-empty-list<Adaptation> $all */
function adapted(array $all): array
{
    $adapted = [];
    foreach ($all as $each) {
        if ($each instanceof Precedence) {
            foreach ($each->instead as &$one) {
                $one = $one + 1;
                $adapted[] = $one;
            }
        }
    }

    return $adapted;
}

abstract class Node
{
}

final class Space extends Node
{
    /** @var list<Node> */
    public $nodes = [];
}

final class Spaces
{
    private function finish(Space $space): void
    {
        if ($space->nodes !== []) {
            $space->nodes = [];
        }
    }

    /** @param list<Node> $all */
    public function gathered(array $all): array
    {
        $result = [];
        $target = &$result;
        $last = null;
        foreach ($all as $node) {
            if ($node instanceof Space) {
                if ($last !== null) {
                    $this->finish($last);
                }
                if ($node->nodes === null) {
                    $node->nodes = [];
                    $target = &$node->nodes;
                    $result[] = $node;
                } else {
                    $result[] = $node;
                    $target = &$result;
                }
                $last = $node;
            } else {
                $target[] = $node;
            }
        }
        if ($last !== null) {
            $this->finish($last);
        }

        return $result;
    }
}

function writtenElsewhere(Box $box, bool $flag): array
{
    $items = ['a' => 1];
    $box->value = 2;
    if ($flag) {
        $some = &$box->value;
    } else {
        $some = &$items['a'];
    }
    $box->value = 'other';

    return [$some, $items];
}
