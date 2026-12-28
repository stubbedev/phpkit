<?php

namespace UnknownInvokables;

/** @param Missing $m */
function missing($m): void
{
    call_user_func($m);
}

final class Plain
{
}

final class Callable_
{
    public function __invoke(): void
    {
    }
}

function known(Plain $p, Callable_ $c): void
{
    call_user_func($c);
    call_user_func($p);
}
