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

$command = new \Symfony\Component\Console\Command\Command('traced');
$command->setProcessTitle('title');
$traced = new \Symfony\Component\Console\Command\TraceableCommand($command, new Stopwatch());
$title = \Closure::bind(fn (): string => $this->processTitle, $traced, \Symfony\Component\Console\Command\Command::class)();
$invokable = static fn (): int => 0;
$traced->setCode(new \Symfony\Component\Console\Command\InvokableCommand($command, $invokable));

return $calls === ['first', 'stopping'] && count($dispatcher->getCalledListeners()) === 2
    && $title === 'title'
    && $traced->invokableCommandInfo['line'] === (new \ReflectionFunction($invokable))->getStartLine();
