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

$undefined = 0;
set_error_handler(static function (int $level, string $message) use (&$undefined): bool {
    $undefined += str_contains($message, 'Undefined variable') ? 1 : 0;

    return true;
});
$logger = new class extends \Psr\Log\AbstractLogger {
    public array $contexts = [];

    public function log($level, string|\Stringable $message, array $context = []): void
    {
        $this->contexts[(string) $message][] = array_keys($context);
    }
};
foreach ([$logger, null] as $used) {
    $logged = new \Symfony\Component\EventDispatcher\Debug\TraceableEventDispatcher(
        new \Symfony\Component\EventDispatcher\EventDispatcher(),
        new Stopwatch(),
        $used,
    );
    $logged->addListener('event', static fn (\Symfony\Contracts\EventDispatcher\Event $event) => $event->stopPropagation(), 1);
    $logged->addListener('event', static fn () => null);
    $logged->dispatch(new \Symfony\Contracts\EventDispatcher\Event(), 'event');
}
restore_error_handler();

return $calls === ['first', 'stopping'] && count($dispatcher->getCalledListeners()) === 2
    && $undefined === 0 && $logger->contexts['Listener "{listener}" was not called for event "{event}".'] === [['event', 'listener']];
