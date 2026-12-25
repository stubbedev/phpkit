<?php

namespace App\PassedObjects;

interface Reads
{
    public function read(Item $item): void;
}

final class Item
{
    public ?string $name = null;
    public ?string $label = null;
    /** @var array{first?: int} */
    public array $options = [];

    public function rename(): void
    {
        $this->name = null;
    }

    public function shown(): void
    {
        echo $this->label ?? '';
    }

    public function keptByAReader(Eater $eater): int
    {
        if ($this->name === null) {
            return 0;
        }
        $eater->read($this);

        return \strlen($this->name);
    }

    public function writtenByAnEater(Eater $eater): int
    {
        if ($this->name === null) {
            return 0;
        }
        $eater->eat($this);

        return \strlen($this->name);
    }

    public function keptByAStore(): int
    {
        if ($this->name === null) {
            return 0;
        }
        $store = new Store($this);
        $store->show();

        return \strlen($this->name);
    }
}

final class Store
{
    public function __construct(private Item $item)
    {
        $item->shown();
    }

    public function show(): void
    {
        $this->item->shown();
    }
}

final class Eater
{
    public function read(Item $item): void
    {
        echo $item->name ?? '', $item->label ?? '';
    }

    public function eat(Item $item): void
    {
        $item->name = null;
    }

    public function eatAndTell(Item $item): bool
    {
        $item->name = null;

        return true;
    }

    public function eatThrough(Item $item): void
    {
        $this->eat($item);
    }

    public function eatInTheItem(Item $item): void
    {
        $item->rename();
    }

    public function eatOption(Item $item): void
    {
        unset($item->options['first']);
    }

    public function eatByAnotherName(Item $item): void
    {
        $other = $item;
        $other->name = null;
    }

    public function eatByAnyName(Item $item, string $property): void
    {
        $item->$property = null;
    }

    public function handOn(Item $item, callable $use): void
    {
        $use($item);
    }

    public function readAgain(Item $item, int $times): void
    {
        if ($times > 0) {
            $this->readAgain($item, $times - 1);
        }
    }
}

function clears(Item $item): void
{
    $item->label = null;
    $store = new Store($item);
    $store->show();
}

function kept(Item $item, Eater $eater): int
{
    if ($item->name === null) {
        return 0;
    }
    $eater->read($item);
    $eater->readAgain(times: 3, item: $item);
    clears($item);

    return \strlen($item->name);
}

function written(Item $item, Eater $eater, Reads $reads, callable $use): int
{
    if ($item->name === null) {
        return 0;
    }
    $eater->eat($item);
    $length = \strlen($item->name);
    if ($item->name === null) {
        return 0;
    }
    $eater->eatThrough($item);
    $length += \strlen($item->name);
    if ($item->name === null) {
        return 0;
    }
    $eater->eatInTheItem($item);
    $length += \strlen($item->name);
    if ($item->name === null) {
        return 0;
    }
    $eater->eatByAnotherName($item);
    $length += \strlen($item->name);
    if ($item->name === null) {
        return 0;
    }
    $eater->eatByAnyName($item, 'name');
    $length += \strlen($item->name);
    if ($item->name === null) {
        return 0;
    }
    $eater->handOn($item, $use);
    $length += \strlen($item->name);
    if ($item->name === null) {
        return 0;
    }
    $reads->read($item);

    return $length + \strlen($item->name);
}

function options(Item $item, Eater $eater): int
{
    if (!isset($item->options['first'])) {
        return 0;
    }
    $eater->read($item);
    $first = $item->options['first'];
    $eater->eatOption($item);

    return $first + $item->options['first'];
}

function told(Item $item, Eater $eater): int
{
    if ($item->name === null) {
        return 0;
    }
    $eater->eatAndTell($item);

    return \strlen($item->name);
}

function counts(\stdClass $state, string $text): void
{
    $state->mark += \strlen($text);
    $state->regex .= $text;
    ++$state->mark;
}

function resets(\stdClass $state): void
{
    $state->mark += 1;
    $state->mark = null;
}

/**
 * @param list<string> $texts
 * @return array<int, string>
 */
function counted(array $texts): array
{
    $state = (object) ['regex' => '', 'mark' => 0];
    $list = [];
    foreach ($texts as $text) {
        $starting = $state->mark;
        $state->mark += \strlen($text);
        counts($state, $text);
        $list[$starting] = $text;
    }

    return $list;
}

/** @return array<int, string> */
function reset(): array
{
    $state = (object) ['mark' => 0];
    $state->mark += 1;
    resets($state);

    return [$state->mark => 'a'];
}
