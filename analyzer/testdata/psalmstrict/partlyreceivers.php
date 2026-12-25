<?php

namespace PartlyReceivers;

class Counter
{
    public int $count = 0;

    public function add(string $name): void
    {
    }
}

class Label
{
    public string $text = '';
}

function maybeNull(?Counter $first, ?Counter $second, ?Counter $third, ?Counter $fourth, ?Counter $fifth, mixed $value): void
{
    $first->add($value);
    $second->add([]);
    $third->count = 'many';
    $fourth->missing();
    echo $fifth->absent;
}

function lacked(Counter|Label $either, Counter|string $partly): void
{
    $either->add([]);
    $partly->add([]);
    $partly->count = 'many';
}
