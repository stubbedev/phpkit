<?php

$process = static function (mixed $events): bool {
    $container = new \Symfony\Component\DependencyInjection\ContainerBuilder();
    $container->register('event_dispatcher', \Symfony\Component\EventDispatcher\EventDispatcher::class);
    $container->setParameter('event_dispatcher.hot_path_events', $events);
    $container->setParameter('event_dispatcher.no_preload_events', []);
    try {
        (new \Symfony\Component\EventDispatcher\DependencyInjection\RegisterListenersPass())->process($container);

        return is_array($events);
    } catch (\TypeError $error) {
        return !is_array($events) && str_starts_with($error->getMessage(), 'array_flip()');
    }
};

return array_all([['kernel.request'], [], 'kernel.request', 1, 1.5, true, null], $process);
