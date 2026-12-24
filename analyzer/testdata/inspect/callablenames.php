<?php

namespace Inspect\CallableNames;

/** @param callable-string $name */
function compared(string $name, bool $either): void
{
    $same = $name === 'trim';
    $unknown = $name === 'no_such_function';
    if ($name === 'trim') {
        $held = $name;
    } else {
        $other = $name;
    }
    if (\in_array($name, ['no_such_function', 'trim'], true)) {
        $listed = $name;
    }
    $joined = $either ? $name : 'trim';
    $widened = $either ? $name : 'no_such_function';
}

/**
 * @param 'trim'|'nope' $mixed
 * @param 'trim'|'ltrim' $every
 * @param 'nope'|'none' $none
 * @param 'trim'|\Closure|'nope'|int $any
 */
function checked(string $mixed, string $every, string $none, \Closure|int|string $any): void
{
    if (\is_callable($mixed)) {
        $yes = $mixed;
    } else {
        $no = $mixed;
    }
    if (\is_callable($every)) {
        $all = $every;
    }
    if (\is_callable($none)) {
        $nothing = $none;
    }
    if (\is_callable($any)) {
        $called = $any;
    } else {
        $rest = $any;
    }
}

function narrowed(string $text): void
{
    if (\is_callable($text) && $text === 'trim') {
        $named = $text;
    }
    if ($text === 'trim' && \is_callable($text)) {
        $checked = $text;
    }
}
