<?php

namespace App\CalledClosureWrites;

function changed(int|string $value): void
{
    $change = function () use (&$value): void { $value = 'text'; };
    if (\is_int($value)) {
        $change();
        if (\is_string($value)) {
            echo 'changed';
        }
    }
}

function changedByBuiltin(int|string $value): void
{
    $change = function () use (&$value): void { $value = 'text'; };
    if (\is_int($value)) {
        \array_map($change, [1]);
        if (\is_string($value)) {
            echo 'changed';
        }
    }
}

function notCalled(int|string $value): void
{
    $change = function () use (&$value): void { $value = 'text'; };
    if (\is_int($value)) {
        if (\is_string($value)) {
            $change();
        }
    }
}

function onlyRead(int|string $value): void
{
    $show = function () use (&$value): void { echo $value; };
    if (\is_int($value)) {
        $show();
        if (\is_string($value)) {
            echo 'never';
        }
    }
}

function copied(int|string $value): void
{
    $change = function () use ($value): void { $value = 'text'; echo $value; };
    if (\is_int($value)) {
        $change();
        if (\is_string($value)) {
            echo 'never';
        }
    }
}

function neverWritten(int|string $value): void
{
    $change = function () use (&$value): void { $value = 'text'; };
    if (\is_int($value)) {
        $change();
        if (\is_array($value)) {
            echo 'never';
        }
    }
}

changed(1);
changedByBuiltin(1);
notCalled(1);
onlyRead(1);
copied(1);
neverWritten(1);
