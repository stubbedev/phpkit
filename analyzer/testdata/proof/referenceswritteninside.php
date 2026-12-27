<?php

namespace ReferencesWrittenInside;

final class Box
{
    public mixed $value = 1;

    public function change(): void
    {
        $this->value = 5;
    }
}

function calledAsAnArray(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->value;
    }
    $value = 1;
    [$box, 'change']();

    return $value === 1;
}

function calledByName(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->value;
    }
    $value = 1;
    call_user_func([$box, 'change']);

    return $value === 1;
}

function calledAsAClosure(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->value;
    }
    $value = 1;
    $change = $box->change(...);
    $change();

    return $value === 1;
}

/** @return \Generator<int, int> */
function changing(Box $box): \Generator
{
    yield 1;
    $box->change();
}

function writtenByAGenerator(Box $box, bool $flag): bool
{
    $value = 0;
    if ($flag) {
        $value = &$box->value;
    }
    $value = 1;
    foreach (changing($box) as $step) {
    }

    return $value === 1;
}
