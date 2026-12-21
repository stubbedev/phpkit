<?php

namespace NeverArguments;

/**
 * @template V
 * @template R
 */
class Pair
{
}

/**
 * @template R
 * @param Pair<never, R> $pair
 * @return Pair<int, R>
 */
function given(Pair $pair): Pair
{
    return $pair;
}

/**
 * @param Pair<int, string> $pair
 * @return Pair<never, string>
 */
function wanted(Pair $pair): Pair
{
    return $pair;
}
