<?php

namespace ObjectShapeValues;

final class Holder
{
    /**
     * @param object{'make': \Closure(static, array): int} $quoted
     * @param object{items: array} $bare
     * @param object{items: list<int>} $typed
     */
    public function take($quoted, $bare, $typed): void
    {
    }
}
