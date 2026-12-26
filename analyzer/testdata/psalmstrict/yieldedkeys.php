<?php

namespace YieldedKeys;

/** @return iterable<string> */
function counted(): iterable
{
    yield 'a';
}

if (!\function_exists('YieldedKeys\later')) {
    /** @return iterable<string> */
    function later(): iterable
    {
        yield 'a';
    }
}

/** @return iterable<string> */
function handed(iterable $x): iterable
{
    return $x;
}

function calls(Rules $rules): array
{
    $kept = Rules::plain();
    $new = new Rules();

    return [
        [...Rules::plain()],
        [...Rules::objects()],
        [...Rules::stringKeys('a')],
        [...Rules::generator()],
        [...Rules::first(2)],
        [...Rules::second(2)],
        [...Rules::badFirst(2)],
        [...Rules::badSecond(2)],
        [...$rules->own()],
        [...$rules->fixed()],
        [...$new->own()],
        [...$kept],
        [...Rules::lambda()],
        [...counted()],
        [...later()],
        [...handed([])],
        max(...Rules::plain()),
        max(...Rules::objects()),
    ];
}
