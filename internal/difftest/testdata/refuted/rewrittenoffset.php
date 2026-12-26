<?php

use Symfony\Component\DependencyInjection\ContainerBuilder;
use Symfony\Component\EventDispatcher\DependencyInjection\RegisterListenersPass;
use Symfony\Component\EventDispatcher\EventDispatcher;

final class RewrittenListener
{
    public function onKept(): void {}

    public function __invoke(): void {}
}

$container = new ContainerBuilder();
$container->register('event_dispatcher', EventDispatcher::class);
$container->register('rewritten', RewrittenListener::class)
    ->addTag('kernel.event_listener', ['event' => 'kept'])
    ->addTag('kernel.event_listener', ['event' => 'app.other_event']);
(new RegisterListenersPass())->process($container);

return array_map(static fn (array $call): string => $call[1][1][1], $container->getDefinition('event_dispatcher')->getMethodCalls()) === ['onKept', '__invoke'];
