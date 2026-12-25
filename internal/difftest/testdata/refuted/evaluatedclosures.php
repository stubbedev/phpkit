<?php

use Carbon\CarbonInterval;
use Illuminate\Database\Eloquent\Collection;
use Illuminate\Http\Client\Factory;
use Illuminate\Http\Client\PendingRequest;
use Illuminate\Http\Resources\JsonApi\RelationResolver;
use Illuminate\Support\Sleep;

$failing = static function (int $attempt): int {
    return $attempt > 1 ? $attempt : throw new RuntimeException();
};
Sleep::fake();
$retried = retry(2, $failing, static fn (int $attempt, Throwable $e): CarbonInterval => CarbonInterval::milliseconds(5));
$counted = retry(2, $failing, static fn (int $attempt, Throwable $e): int => 7);
Sleep::fake(false);

$request = (new PendingRequest(new Factory()))->retry(2, static fn (int $attempt, mixed $e): int => $attempt * 10);
$delay = (new ReflectionMethod($request, 'retryDelayInMilliseconds'))->invoke($request, 3, null);

$related = new Collection();
$resolved = (new RelationResolver('related', static fn (mixed $resource): Collection => $resource))->handle($related);

return $retried === 2 && $counted === 2 && $delay === 30 && $resolved === $related;
