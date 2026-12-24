<?php

namespace Symfony\Component\Stopwatch;

class Stopwatch
{
    public function start(string $name, ?string $category = null): self
    {
        return $this;
    }

    public function isStarted(): bool
    {
        return true;
    }

    public function stop(): void {}
}

$dispatcher = new \Symfony\Component\EventDispatcher\Debug\TraceableEventDispatcher(
    new \Symfony\Component\EventDispatcher\EventDispatcher(),
    new Stopwatch(),
    new \Psr\Log\NullLogger(),
);
$calls = [];
$added = static function () use (&$calls): void {
    $calls[] = 'added';
};
$dispatcher->addListener('event', static function () use ($dispatcher, $added, &$calls): void {
    $calls[] = 'first';
    $dispatcher->addListener('event', $added);
});
$dispatcher->addListener('event', static function (\Symfony\Contracts\EventDispatcher\Event $event) use (&$calls): void {
    $calls[] = 'stopping';
    $event->stopPropagation();
}, -1);
$dispatcher->dispatch(new \Symfony\Contracts\EventDispatcher\Event(), 'event');

return $calls === ['first', 'stopping'] && count($dispatcher->getCalledListeners()) === 2;
