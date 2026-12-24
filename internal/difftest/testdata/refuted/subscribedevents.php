<?php

final class SubscribesInEveryForm implements \Symfony\Component\EventDispatcher\EventSubscriberInterface
{
    public static function getSubscribedEvents(): array
    {
        return ['name' => 'on', 'priority' => ['on', 5], 'several' => [['on', 5], ['on']]];
    }

    public function on(): void {}
}

set_error_handler(static fn (int $level, string $message) => throw new \ErrorException($message));
try {
    $dispatcher = new \Symfony\Component\EventDispatcher\EventDispatcher();
    $dispatcher->addSubscriber(new SubscribesInEveryForm());
    $added = array_map(count(...), $dispatcher->getListeners());
    $dispatcher->removeSubscriber(new SubscribesInEveryForm());
} finally {
    restore_error_handler();
}

return $added === ['name' => 1, 'priority' => 1, 'several' => 2];
