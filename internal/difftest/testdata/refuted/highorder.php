<?php

use Illuminate\Events\InvokeQueuedClosure;
use Illuminate\Http\Client\Factory;
use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\AnonymousResourceCollection;
use Illuminate\Http\Resources\Json\JsonResource;
use Illuminate\Http\Resources\Json\ResourceCollection;
use Illuminate\Process\Factory as Processes;
use Illuminate\Process\InvokedProcessPool;
use Illuminate\Support\Collection;

$caught = [];
(new InvokeQueuedClosure())->failed(null, ['given'], [static function (string $given, Exception $failure) use (&$caught): void {
    $caught[] = $given.$failure->getMessage();
}], new Exception(' and failed'));

$http = new Factory();
$http->fake(static fn (Illuminate\Http\Client\Request $request) => $http->response($request->url()));
$answered = $http->get('http://example.org/a')->body();

$item = new class {
    public string $name = 'item';

    public function toArray(Request $request): array
    {
        return ['path' => $request->path()];
    }
};
$request = Request::create('/shown');
$plain = new class([]) extends ResourceCollection {
};
$plain->collection = new Collection([$item]);
$wrapped = new AnonymousResourceCollection([['name' => 'kept']], JsonResource::class);

$processes = new Processes();
$running = $processes->describe()->output('out')->errorOutput('err')->iterations(3);
$started = $processes->fake(['*' => $running])->start('list');
$pool = new InvokedProcessPool([$started]);
$running = count($pool->running());
$signalled = $pool->signal(15)->all() === [$started];
$stopped = $pool->stop()->all() === [$started];
$result = $pool->wait()->collect()->first();
$grouped = (new Collection([['a' => 1, 'b' => 2]]))->groupBy(['a', 'b']);

return $caught === ['given and failed']
    && $answered === 'http://example.org/a'
    && $plain->toArray($request) === [['path' => 'shown']]
    && $wrapped->toArray($request) === [['name' => 'kept']]
    && $grouped->get(1)->get(2)->all() === [['a' => 1, 'b' => 2]]
    && $running === 1 && $signalled && $stopped
    && $result->output() === "out\n" && $result->errorOutput() === "err\n"
    && (new Collection([$item]))->map->name->all() === ['item'];
