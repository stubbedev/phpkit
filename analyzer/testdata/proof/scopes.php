<?php

namespace Scopes;

final class Bound
{
}

function rebound(\Closure $closure, Bound $bound, \ArrayObject $builtin, object $any): void
{
    $closure->bindTo($bound);
    $closure->bindTo($bound, Bound::class);
    $closure->bindTo($bound, 'static');
    $closure->bindTo($bound, \ArrayObject::class);
    \Closure::bind($closure, $bound, $any);
    \Closure::bind($closure, null, $bound);
    $closure->call($bound);
    $closure->call($builtin);
}
