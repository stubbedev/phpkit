<?php

declare(strict_types=1);

use Illuminate\Config\Repository;
use Illuminate\Container\Container;
use Illuminate\Filesystem\FilesystemManager;
use Illuminate\Http\Client\Factory;
use Illuminate\Http\Client\Response;

error_clear_last();

$container = new Container();
$container->instance('config', new Repository(['filesystems' => ['disks' => ['base' => ['driver' => 'recording', 'prefix' => 'outer']]]]));
$disks = new FilesystemManager($container);
$disks->extend('recording', static fn (Container $app, array $config): ArrayObject => new ArrayObject($config));
$prefix = static fn (string|array $disk): string => $disks->createScopedDriver(['disk' => $disk, 'prefix' => 'inner'])['prefix'];

$seen = [];
$http = new Factory();
$http->fake(static function ($request) use (&$seen) {
    $seen[] = $request->header('X-Added');

    return Factory::response('first');
});
$response = $http
    ->beforeSending(static fn ($request) => $request->toPsrRequest()->withHeader('X-Added', 'yes'))
    ->afterResponse(static fn (Response $response): Response => new Response($response->toPsrResponse()->withHeader('X-Replaced', 'yes')))
    ->get('http://localhost/');

return $prefix('base') === 'outer'.DIRECTORY_SEPARATOR.'inner'
    && $prefix(['driver' => 'recording']) === 'inner'
    && $seen === [['yes']]
    && $response->header('X-Replaced') === 'yes'
    && $response->body() === 'first'
    && error_get_last() === null;
