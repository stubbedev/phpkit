<?php

use Illuminate\Http\Client\ResponseSequence;
use Illuminate\Support\Defer\DeferredCallback;
use Illuminate\Support\Defer\DeferredCallbackCollection;
use Illuminate\Support\LazyCollection;
use Illuminate\Support\Testing\Fakes\BusFake;

$called = false;
$deferred = new DeferredCallbackCollection();
$deferred[] = new DeferredCallback(static function () use (&$called): void {
    $called = true;
});
$deferred->invokeWhen(static fn (): bool => true);

$fake = (new ReflectionClass(BusFake::class))->newInstanceWithoutConstructor();
$command = new stdClass();
foreach (['commands', 'commandsSync', 'commandsAfterResponse'] as $property) {
    (new ReflectionProperty(BusFake::class, $property))->setValue($fake, [stdClass::class => [$command]]);
}
foreach (['dispatched', 'dispatchedSync', 'dispatchedAfterResponse'] as $method) {
    if ($fake->$method(stdClass::class)->all() !== [$command]) {
        return false;
    }
}

return $called
    && (new LazyCollection([1, 1, 2]))->skipWhile(1)->values()->all() === [2]
    && (new ReflectionMethod(ResponseSequence::class, '__invoke'))->getNumberOfParameters() < 2
    && (static fn (): bool => true)(1, 2, 3);
