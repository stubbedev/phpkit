<?php

namespace Nullablekeys;

/** @param array<mixed> $a */
function before(array $a): int
{
    return key($a) - 1;
}

/** @param array<mixed> $a */
function known(array $a): int
{
    return ((int) key($a)) - 1;
}
