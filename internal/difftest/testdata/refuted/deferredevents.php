<?php

$events = new Illuminate\Events\Dispatcher();
$heard = [];
$events->listen('done', static function (string $value) use (&$heard): void {
    $heard[] = $value;
});
$events->defer(static function () use ($events): void {
    $events->dispatch('done', ['first']);
    $events->dispatch('done', ['second']);
});

return $heard === ['first', 'second'];
