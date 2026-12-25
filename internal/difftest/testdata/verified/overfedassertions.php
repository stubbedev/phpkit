<?php

namespace Difftest\Verified;

function assertRan(\Closure|string $callback, object $process, object $result): bool
{
    $callback = $callback instanceof \Closure ? $callback : fn ($process): bool => $process::class === $callback;

    return $callback($process, $result);
}

function assertSent(mixed $url, object $request, ?object $response): bool
{
    $callback = is_callable($url) ? $url : function ($request) use ($url): bool {
        return $request::class === $url;
    };

    return $callback($request, $response);
}

$subject = new \stdClass();
$thrown = 0;
foreach ([assertRan(...), assertSent(...)] as $assertion) {
    try {
        $assertion(is_object(...), $subject, $subject);
    } catch (\ArgumentCountError) {
        ++$thrown;
    }
}

return $thrown === 2 && assertRan(\stdClass::class, $subject, $subject);
