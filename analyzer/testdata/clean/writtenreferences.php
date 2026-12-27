<?php

namespace Clean\WrittenReferences;

final class Box
{
    public int $number = 1;
    public int|string $text = 1;
    public ?int $missing = null;
    public mixed $any = 1;
    /** @var array<string, int> */
    public array $items = ['a' => 1];
    /** @var array<string, array<string, int>> */
    public array $rows = ['a' => ['b' => 1]];
    public static mixed $shared = 1;

    public function change(): void
    {
        $this->number = 5;
        $this->any = 5;
    }

    public static function changeShared(): void
    {
        self::$shared = 5;
    }

    public static function sharedByCall(bool $flag): bool
    {
        $value = 0;
        if ($flag) {
            $value = &self::$shared;
        }
        $value = 1;
        self::changeShared();

        return $value === 1;
    }

    public static function sharedByClosure(bool $flag): bool
    {
        $value = 0;
        if ($flag) {
            $value = &self::$shared;
        }
        $value = 1;
        $write = static function (): void {
            self::$shared = 5;
        };
        $write();

        return $value === 1;
    }
}

function write(int &$number): void
{
    $number = 5;
}

function stepped(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    $box->number++;

    return $value === 1;
}

function steppedBefore(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    --$box->number;

    return $value === 1;
}

function combined(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    $box->number += 4;

    return $value === 1;
}

function appended(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->text;
    }
    $value = 1;
    $box->text .= '5';

    return $value === 1;
}

function filledIn(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->missing;
    }
    $value = null;
    $box->missing ??= 5;

    return $value === null;
}

function iteratedInto(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    foreach ([5] as $box->number) {
    }

    return $value === 1;
}

function destructured(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    ['a' => $box->number] = ['a' => 5];

    return $value === 1;
}

function destructuredByALoop(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    foreach ([['a' => 5]] as ['a' => $box->number]) {
    }

    return $value === 1;
}

function writtenByAnotherReference(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    $other = &$box->number;
    $other = 5;

    return $value === 1;
}

function writtenByAWalk(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->any;
    }
    $value = 1;
    $items = [1];
    array_walk($items, function (int $item) use ($box): void {
        $box->any = 5;
    });

    return $value === 1;
}

function writtenByAReplacement(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->any;
    }
    $value = 1;
    preg_replace_callback('/a/', function (array $found) use ($box): string {
        $box->any = 5;

        return '';
    }, 'a');

    return $value === 1;
}

function writtenByAnArrowFunction(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->any;
    }
    $value = 1;
    $write = fn (): int => $box->any = 5;
    $write();

    return $value === 1;
}

function writtenByAClosure(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->any;
    }
    $value = 1;
    $write = function () use ($box): void {
        $box->any = 5;
    };
    $write();

    return $value === 1;
}

function writtenByAMethod(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->any;
    }
    $value = 1;
    $box->change();

    return $value === 1;
}

function passedByReference(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->number;
    }
    $value = 1;
    write($box->number);

    return $value === 1;
}

function itemWritten(Box $box, bool $flag): bool
{
    $value = [];
    if ($flag) {
        $value = &$box->items;
    }
    $value = ['a' => 1];
    $box->items['a'] = 5;

    return $value === ['a' => 1];
}

function itemOfAnItemWritten(Box $box, bool $flag): bool
{
    $value = [];
    if ($flag) {
        $value = &$box->rows;
    }
    $value = ['a' => ['b' => 1]];
    $box->rows['a']['b'] = 5;

    return $value === ['a' => ['b' => 1]];
}

function anyItemWritten(Box $box, bool $flag, string $key): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->items['a'];
    }
    $value = 1;
    $box->items[$key] = 5;

    return $value === 1;
}

function anyItemStepped(Box $box, bool $flag, string $key): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->items['a'];
    }
    $value = 1;
    $box->items[$key]++;

    return $value === 1;
}

function oneItemWritten(Box $box, bool $flag, string $key): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->items[$key];
    }
    $value = 1;
    $box->items['a'] = 5;

    return $value === 1;
}

function itemOfAnyRowWritten(Box $box, bool $flag, string $key): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->rows['a']['b'];
    }
    $value = 1;
    $box->rows[$key]['b'] = 5;

    return $value === 1;
}

function rowWritten(Box $box, bool $flag): bool
{
    $value = [];
    if ($flag) {
        $value = &$box->rows['a'];
    }
    $value = ['b' => 1];
    $box->rows['a']['b'] = 5;

    return $value === ['b' => 1];
}

function anyItemWrittenByReference(Box $box, bool $flag, string $key): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->items['a'];
    }
    $value = 1;
    $other = &$box->items[$key];
    $other = 5;

    return $value === 1;
}

function itemsWrittenByALoop(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->items['a'];
    }
    $value = 1;
    foreach ($box->items as &$item) {
        $item = 5;
    }

    return $value === 1;
}
