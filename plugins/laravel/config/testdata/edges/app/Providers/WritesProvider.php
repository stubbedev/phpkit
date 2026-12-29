<?php

namespace Edges\Providers;

use Illuminate\Contracts\Config\Repository;
use Illuminate\Support\Facades\Cache;
use Illuminate\Support\Facades\Config;
use Illuminate\Support\ServiceProvider;

class WritesProvider extends ServiceProvider
{
    private array $files = ['base'];

    public function register(): void
    {
        config()->push('edges.list', 'c');
        config()->prepend('edges.list', 'a');
        config()->push('edges.made', 1);
        $config = $this->app->make('config');
        $config['edges.offset'] = 1;
        $config['edges.offset'] = $config['edges.offset'] + 1;
        unset($config['edges.gone']);
        $config->set(['edges.many.a' => 1, 'edges.many.b' => ['c' => 2]]);
        $config->set('edges.null');
        $config->set(value: 'named', key: 'edges.named');
        $this->mergeConfigFrom(path: __DIR__ . '/../../more/base.php', key: 'edges');
        $this->replaceConfigRecursivelyFrom(dirname(__DIR__, 2) . '/more/base.php', 'edges');
        $this->app['config']->set('old', array_merge(['a' => 1], $this->app['config']->get('old', [])));
        $this->app['config']->set('edges.required', require __DIR__ . '/../../more/base.php');
        config(['edges.many' => 'replaced', 'edges.random' => random_int(0, 1) ? 'yes' : 'no']);
        config(['5' => 'five', 'numbers.0' => 'zero', 'numbers.1' => 'one']);
    }

    public function boot(Repository $repository): void
    {
        $repository->set('edges.injected', $repository->get('app.name'));
        Config::set('edges.facade', Config::get('edges.none', 'default'));
        Cache::setDefaultDriver('file');
        tap(config(), function (Repository $in): void {
            $in->set('edges.tapped', true);
        });
        collect(['x', 'y'])->each(fn (string $name) => config(["each.{$name}" => true]));
        array_map([$this, 'setMapped'], ['m', 'n']);
        array_walk($this->files, function (string $file): void {
            config(['walked' => $file]);
        });
    }

    public function setMapped(string $name): void
    {
        config(['mapped' => $name]);
    }
}
