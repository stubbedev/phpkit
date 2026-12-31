<?php
namespace App\Http;

use App\Services\Ledger;
use App\Services\Mailer;
use Illuminate\Contracts\Container\Container;
use Illuminate\Foundation\Application;
use Illuminate\Support\Facades\App;

function keys(Application $app, Container $container, string $key): void
{
    $helper = app('clock');
    $resolved = resolve('clock');
    $offset = $app['clock'];
    $made = $app->make('clock');
    $madeWith = $app->makeWith('clock', []);
    $contract = $container->make('clock');
    $facade = App::make('clock');
    $either = app(rand(0, 1) ? 'clock' : 'cache');
    $chained = app('mail');
    $interface = app(Mailer::class);
    $itself = app(Ledger::class);
    $coreContract = app(\Illuminate\Contracts\Cache\Factory::class);
    $constructed = app('cache');
    $extended = app('url');
    $factory = app('view');
    $declared = app('declared');
    $promised = app('promised');
    $driver = app('cache.store');
    $unseen = app('unseen');
    $disputed = app('disputed');
    $decorated = app('decorated');
    $version = app('version');
    $loop = app('loop');
    $eitherUnknown = app(rand(0, 1) ? 'clock' : 'nothing');
    $unknown = app('nothing');
    $dynamic = app($key);
    $container = app();
    $offsetUnknown = $app['nothing'];
    $aliased = app(\Disputed::class);
    $listed = app('listed');
    $listedAsDeclared = app('Listed');
    $steady = app(\App\Services\Steady::class);
    $boundInABranch = app(\App\Services\Watch::class);
    $boundInABranchOnly = app(\App\Services\Timed::class);
    $boundUnlessLeft = app(\App\Services\Bell::class);
    $boundOverTheCore = app('filesystem.disk');
}
