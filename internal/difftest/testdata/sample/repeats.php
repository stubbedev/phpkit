<?php

namespace Sample;

final class Pair
{
    public int $a = 0;
    public int $b = 0;
    public int $c = 0;
    public int $d = 0;
    public int $e = 0;
}

/** @return list<int> */
function repeated(?Pair $pair): array
{
    return [$pair->a, $pair->b, $pair->c, $pair->d, $pair->e, $pair->a];
}
