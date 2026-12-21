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

/** @param \Closure|array{class-string, string} $listener */
function invokeClosure($listener): mixed
{
    if (is_array($listener) && is_string($listener[0])) {
        return null;
    }
    return $listener();
}

/** @param \Closure|array{class-string, string} $listener */
function invokeUnlessSet($listener): mixed
{
    if (is_array($listener) && isset($listener[0])) {
        return null;
    }
    return $listener();
}
