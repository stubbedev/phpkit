<?php

use GuzzleHttp\Promise\Promise;
use GuzzleHttp\Promise\PromiseInterface;

$lists = [new ReflectionProperty(Promise::class, 'handlers'), new ReflectionProperty(Promise::class, 'handlersBefore')];
$forward = static function (int $outer, int $inner): Promise {
    $first = new Promise();
    $next = new Promise();
    for ($i = 0; $i < $outer; $i++) {
        $first->then($i % 2 === 0 ? 'strlen' : null, null);
    }
    for ($i = 0; $i < $inner; $i++) {
        $next->then(null, static fn (mixed $reason): mixed => $reason);
    }
    $first->resolve($next);

    return $next;
};

if ((string) (new ReflectionFunction('array_reverse'))->getReturnType() !== 'array') {
    return false;
}
foreach ([[1, 1], [3, 1], [1, 3], [2, 0]] as [$outer, $inner]) {
    $promise = $forward($outer, $inner);
    $count = 0;
    foreach ($lists as $list) {
        if (!$list->isPrivate()) {
            return false;
        }
        foreach ($list->getValue($promise) as $handler) {
            $count++;
            if (!is_array($handler) || array_keys($handler) !== [0, 1, 2] || !$handler[0] instanceof PromiseInterface
                || $handler[1] !== null && !is_callable($handler[1]) || $handler[2] !== null && !is_callable($handler[2])) {
                return false;
            }
        }
    }
    if ($count !== $outer + $inner) {
        return false;
    }
}

return true;
