<?php

namespace Strict\TemplateCallables;

interface Thenable
{
    public function then(): void;
}

final class Waiter
{
    /** @param (callable(): void)|null $wait */
    public static function on(?callable $wait): void
    {
    }
}

/**
 * @template T
 * @template O of object
 * @template N of Thenable
 * @param T $value
 * @param O $object
 * @param N $thenable
 */
function waits($value, $object, $thenable): void
{
    if (is_object($value) && method_exists($value, 'wait')) {
        Waiter::on([$value, 'wait']);
    }
    if (method_exists($object, 'wait')) {
        Waiter::on([$object, 'wait']);
    }
    if ($value instanceof Thenable) {
        Waiter::on([$value, 'then']);
        Waiter::on([$value, 'wait']);
    }
    Waiter::on([$thenable, 'then']);
    Waiter::on([$thenable, 'wait']);
    Waiter::on([$value, 'then']);
}
