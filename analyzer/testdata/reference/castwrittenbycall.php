<?php

namespace App\CastWrittenByCall;

function measured(\stdClass $state): void
{
    $state->size = 1.5;
}

/** @param list<string> $items */
function afterACondition(array $items, bool $named): void
{
    $state = (object) ['size' => []];
    foreach ($items as $item) {
        if ($named) {
            $state->size = $item;
        }
        if (\is_float($state->size)) {
            echo 'measured';
        }
        measured($state);
    }
}

function straight(bool $named): void
{
    $state = (object) ['size' => []];
    if ($named) {
        $state->size = 'a';
    }
    if (\is_float($state->size)) {
        echo 'never';
    }
    measured($state);
    if ($named) {
        echo 'named';
    }
    if (\is_float($state->size)) {
        echo 'measured';
    }
}
