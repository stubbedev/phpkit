<?php

namespace App\Implicit\Uses;

use App\Implicit\Handlers\{Binder, Composer, Handler, Policy, Rule, Show, Step, Task};
use Illuminate\Auth\Access\Gate;
use Illuminate\Bus\Dispatcher;
use Illuminate\Console\Scheduling\Schedule;
use Illuminate\Container\Container;
use Illuminate\Pipeline\Pipeline;
use Illuminate\Routing\Router;
use Illuminate\Validation\Factory;
use Illuminate\View\Factory as Views;

final class Registers
{
    public function run(Router $router, Container $container, Schedule $schedule, Gate $gate, Factory $validator, Views $views, Pipeline $pipeline, Dispatcher $bus): void
    {
        $router->get('/show', Show::class);
        $router->match(['GET'], '/uses', ['uses' => Show::class, 'as' => 'show']);
        $router->bind('thing', Binder::class);
        $container->call(Task::class);
        $container->call(Task::class, [], 'perform');
        $container->call('App\Implicit\Handlers\Task@perform');
        $schedule->call(Task::class);
        $gate->define('edit', Policy::class);
        $validator->extend('rule', Rule::class);
        $validator->replacer('rule', 'App\Implicit\Handlers\Rule@swap');
        $views->composer('page', Composer::class);
        $pipeline->send(1)->through([Step::class, 'App\Implicit\Handlers\Stage:fast'])->then(fn (int $x): int => $x);
        $pipeline->send(1)->through([Step::class])->via('process')->then(fn (int $x): int => $x);
        $bus->pipeThrough([Step::class]);
        $bus->map([Show::class => Handler::class]);
    }
}
