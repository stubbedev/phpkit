<?php

namespace NarrowedListeners;

/**
 * @param \Closure|array{class-string, string} $listener
 * @return class-string
 */
function listenerClass($listener): string
{
    if (is_array($listener)) {
        return $listener[0];
    }
    return \Closure::class;
}
