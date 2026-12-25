<?php

use GuzzleHttp\Promise\Create;
use GuzzleHttp\Promise\EachPromise;
use GuzzleHttp\Promise\Promise;
use GuzzleHttp\Promise\PromiseInterface;

foreach (['promiseFor', 'rejectionFor'] as $name) {
    if ((string) (new \ReflectionMethod(Create::class, $name))->getReturnType() !== PromiseInterface::class) {
        return false;
    }
}

$thenable = new class {
    public function then(callable $fulfilled): int
    {
        $fulfilled('then');

        return 1;
    }
};
$given = [null, 1, 'strlen', [], new \stdClass(), $thenable, new Promise(), Create::rejectionFor('refused'), Create::promiseFor(2)];

$resolved = 0;
foreach ($given as $value) {
    if ($value instanceof PromiseInterface || $value === $thenable) {
        continue;
    }
    $settled = new Promise();
    $settled->resolve($value);
    if (!$settled->then(static fn(mixed $got): mixed => $got, static fn(): null => null) instanceof PromiseInterface) {
        return false;
    }
    $refused = new Promise();
    $refused->reject($value);
    if (!$refused->then(null, static fn(): null => null) instanceof PromiseInterface || !$refused->then() instanceof PromiseInterface) {
        return false;
    }
    ++$resolved;
}

$walked = [];
$each = new EachPromise([1, null, 'strlen', $thenable, Create::promiseFor(2), Create::rejectionFor('refused')], [
    'fulfilled' => static function (mixed $value) use (&$walked): void {
        $walked[] = $value;
    },
    'rejected' => static function (mixed $reason) use (&$walked): void {
        $walked[] = $reason;
    },
]);
$each->promise()->wait();
sort($walked);

return $resolved === 5 && count($walked) === 6;
