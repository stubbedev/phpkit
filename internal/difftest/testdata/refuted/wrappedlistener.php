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

$dispatched = $calls === ['first', 'stopping'] && count($dispatcher->getCalledListeners()) === 2
    && $title === 'title'
    && $traced->invokableCommandInfo['line'] === (new \ReflectionFunction($invokable))->getStartLine();

namespace Wrapped;

use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Command\InvokableCommand;
use Symfony\Component\Console\Command\TraceableCommand;
use Symfony\Component\EventDispatcher\Debug\TraceableEventDispatcher;
use Symfony\Component\EventDispatcher\Debug\WrappedListener;
use Symfony\Component\EventDispatcher\EventDispatcher;
use Symfony\Component\EventDispatcher\EventDispatcherInterface;
use Symfony\Component\Stopwatch\Stopwatch;

final class HeldListener
{
    public function __invoke(): void {}

    public function listen(): void {}

    public static function hear(): void {}

    private function hidden(): void {}
}

final class RecordedStack extends \SplObjectStorage
{
    public array $keys = [];

    public function offsetSet(mixed $object, mixed $info = null): void
    {
        $this->keys[] = $object;
        parent::offsetSet($object, $info);
    }
}

$kept = static function (): bool {
    $names = static function (?\ReflectionType $type): array {
        $names = array_map(strval(...), $type->getTypes());
        sort($names);

        return $names;
    };
    $returned = new \ReflectionMethod(WrappedListener::class, 'getWrappedListener');
    $taken = (new \ReflectionMethod(WrappedListener::class, '__construct'))->getParameters()[0];
    $held = new \ReflectionProperty(WrappedListener::class, 'listener');
    if ($names($returned->getReturnType()) !== ['array', 'callable'] || $names($taken->getType()) !== ['array', 'callable'] || !$held->isPrivate()) {
        return false;
    }

    $listener = new HeldListener();
    foreach ([$listener, 'strlen', [$listener, 'hidden'], ['a', 'b'], static fn(): int => 1, strlen(...)] as $given) {
        if ((new WrappedListener($given, null, new Stopwatch()))->getWrappedListener() !== $given) {
            return false;
        }
    }

    foreach (['no such function', new \stdClass()] as $given) {
        try {
            new WrappedListener($given, null, new Stopwatch());

            return false;
        } catch (\TypeError) {
        }
    }

    return true;
};

$read = static function (): bool {
    $types = [];
    foreach ([[Command::class, 'code'], [Command::class, 'processTitle'], [Command::class, 'ignoreValidationErrors'], [InvokableCommand::class, 'invokable']] as [$class, $name]) {
        $property = new \ReflectionProperty($class, $name);
        if (!$property->isPrivate()) {
            return false;
        }
        $types[] = (string) $property->getType();
    }
    if ($types !== ['?' . InvokableCommand::class, '?string', 'bool', \ReflectionFunction::class]) {
        return false;
    }

    $command = new Command('a');
    $command->setProcessTitle('title');
    $command->ignoreValidationErrors();
    $callback = static fn(): int => 0;
    $command->setCode($callback);
    $invokable = (new \ReflectionProperty(Command::class, 'code'))->getValue($command);
    $traced = new TraceableCommand($command, new Stopwatch());
    $traced->setCode($invokable);

    return $traced->invokableCommandInfo['line'] === (new \ReflectionFunction($callback))->getStartLine()
        && $traced->ignoreValidation
        && (new TraceableCommand(new Command('b'), new Stopwatch()))->ignoreValidation === false;
};

$counted = static function (): bool {
    $types = array_map(strval(...), (new \ReflectionFunction('array_search'))->getReturnType()->getTypes());
    sort($types);
    if ($types !== ['false', 'int', 'string']) {
        return false;
    }

    $dispatcher = new TraceableEventDispatcher(new EventDispatcher(), new Stopwatch());
    $dispatcher->addListener('a', static function (): void {});
    $dispatcher->addListener('a', static function (): void {});
    $dispatcher->dispatch(new \stdClass(), 'a');
    $dispatcher->dispatch(new \stdClass(), 'a');
    $called = (new \ReflectionProperty(TraceableEventDispatcher::class, 'calledOriginalListeners'))->getValue($dispatcher);
    $infos = (new \ReflectionProperty(TraceableEventDispatcher::class, 'calledListenerInfos'))->getValue($dispatcher);

    return array_map(array_is_list(...), $called[0]) === ['a' => true] && array_column($infos[0]['a'], 'count') === [2, 2];
};

$keyed = static function (): bool {
    foreach (['addListener', 'removeListener'] as $method) {
        foreach ((new \ReflectionMethod(EventDispatcherInterface::class, $method))->getParameters() as $parameter) {
            if ($parameter->isPassedByReference()) {
                return false;
            }
        }
    }

    $held = new HeldListener();
    $listeners = [
        $held,
        $held->listen(...),
        [$held, 'listen'],
        HeldListener::class . '::hear',
        static function (): void {},
        [static fn(): HeldListener => $held, 'listen'],
        new WrappedListener($held, null, new Stopwatch()),
    ];
    $inner = new TraceableEventDispatcher(new EventDispatcher(), new Stopwatch());
    foreach ($listeners as $listener) {
        $inner->addListener('a', $listener);
    }
    $outer = new TraceableEventDispatcher($inner, new Stopwatch());
    $property = new \ReflectionProperty(TraceableEventDispatcher::class, 'callStack');
    $stack = new RecordedStack();
    $property->setValue($outer, $stack);
    $outer->dispatch(new \stdClass(), 'a');

    return $property->isPrivate() && count($stack->keys) === count($listeners)
        && array_unique(array_map(get_class(...), $stack->keys)) === [WrappedListener::class];
};

return $dispatched && $kept() && $read() && $counted() && $keyed();
