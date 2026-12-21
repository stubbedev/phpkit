<?php

namespace ImplicitReturns;

/**
 * @template TReturn of mixed
 * @param \Closure(): TReturn $callback
 * @return TReturn
 */
function transaction(\Closure $callback)
{
    return $callback();
}

/** @return int|null */
function counted(\Closure $callback)
{
    return transaction(function () use ($callback) {
        return $callback(1);
    });
}
