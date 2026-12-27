<?php

namespace Inspect\PathReferences;

class Part
{
    /** @var int|string */
    public $size = 1;
    public ?Part $next = null;

    public function resize(): void
    {
        $this->size = random_int(0, 9);
    }
}

final class NamedPart extends Part
{
    /** @var string */
    public $size = 'small';

    public function resize(): void
    {
        $this->size = 'large';
    }
}

final class Holder
{
    public Part $part;
    /** @var array<string, Part> */
    public array $parts = [];

    public function __construct()
    {
        $this->part = new Part();
    }
}

function narrowed(Holder $holder): array
{
    $size = &$holder->part->size;
    $holder->part->resize();
    if ($holder->part instanceof NamedPart) {
        $followed = true;

        return [$size, $holder->part->size];
    }

    return [$size];
}

function narrowedDeeper(Holder $holder): array
{
    if ($holder->part->next === null) {
        return [];
    }
    $size = &$holder->part->next->size;
    $holder->part->next->resize();
    if ($holder->part->next instanceof NamedPart) {
        $followed = true;

        return [$size, $holder->part->next->size];
    }

    return [$size];
}

function narrowedVariable(Part $part): array
{
    $size = &$part->size;
    $part->resize();
    if ($part instanceof NamedPart) {
        $followed = true;

        return [$size, $part->size];
    }

    return [$size];
}

function narrowedItem(Holder $holder): array
{
    if (!isset($holder->parts['first'])) {
        return [];
    }
    $size = &$holder->parts['first']->size;
    $holder->parts['first']->resize();
    if ($holder->parts['first'] instanceof NamedPart) {
        $followed = true;

        return [$size, $holder->parts['first']->size];
    }

    return [$size];
}

function narrowedBesideAnother(Holder $holder, array $items): array
{
    $size = &$holder->part->size;
    $holder->part->resize();
    $before = $holder;
    if ($items !== []) {
        $item = &$items['first'];
        if ($holder->part instanceof NamedPart) {
            $followed = true;

            return [$size, $item];
        }
    }

    return [$size, $before];
}

final class Anything
{
    public mixed $value = [];
}

function appended(Anything $anything, bool $flag): array
{
    $some = [];
    if ($flag) {
        $some = &$anything->value;
    }
    $some = [1];
    $anything->value[] = 2;

    return [$some];
}
