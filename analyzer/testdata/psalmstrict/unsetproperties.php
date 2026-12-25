<?php

namespace App\UnsetProperties;

final class Known
{
    public int $a = 1;
    public ?Known $in = null;
    /** @var array<string, ?Known> */
    public array $map = [];
}

/** @param object{b: int} $shape */
function untouched(object $x, ?Known $known, ?object $either, object $shape): void
{
    unset($x->a, $x->b->c, $x->d['q']->e);
    unset($known->a, $known->in->a, $known->map['a']->a);
    unset($either->a);
    unset($shape->b);
    unset($x->a->b['q']);
    unset($known->in->in->map['b'], $known->map['a']);
}

/** @param object{b: int} $shape */
function reported(object $x, Known $known, object $shape, \stdClass $free, int $number, ?Known $key): void
{
    unset($x->a['x']);
    unset($known->zz);
    unset($known->in->zz);
    unset($shape->a);
    unset($free->a);
    unset($number->a);
    unset($known->map[$x->zz]->a);
    unset($known->map[$key->a]->a);
    echo $x->never;
}
