<?php

function keyFirst(string $name): string
{
    $all = [];
    $all[$key = $name] = $key;

    return $key;
}

function keyFirstInCompound(string $name): string
{
    $all = [];
    $all[$key = $name . '.'] .= $read = $key;

    return $read;
}

function valueWritesLast(string $name): string
{
    $all = [];
    $all[($key = $name) . '.'] = $key = 'last';

    return $key;
}

function plainKeyIsReadLate(): string
{
    $all = [];
    $key = 'early';
    $all[$key] = $key = 'late';

    return $key;
}

function propertyName(object $of, string $name): string
{
    $of->{$property = $name} = $read = $property;

    return $read;
}

function keyIsAssignedLast(): string
{
    foreach (['a' => 'x'] as $all[$at] => $at) {
        return $at;
    }

    return '';
}
