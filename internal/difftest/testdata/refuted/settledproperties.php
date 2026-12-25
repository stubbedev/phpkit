<?php

use GuzzleHttp\Promise\EachPromise;
use GuzzleHttp\Promise\PromiseInterface;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Command\DumpCompletionCommand;
use Symfony\Component\Console\Command\InvokableCommand;
use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\NullOutput;

$each = new EachPromise((static function () {
    throw new RuntimeException();
    yield;
})());
$command = new InvokableCommand(new Command('a'), static fn (): int => 0);
$command->interact(new ArrayInput([]), new NullOutput());
$shells = new ReflectionProperty(DumpCompletionCommand::class, 'supportedShells');

return $each->promise() instanceof PromiseInterface
    && (new ReflectionProperty(EachPromise::class, 'aggregate'))->isPrivate()
    && (new ReflectionProperty(InvokableCommand::class, 'interactions'))->getValue($command) === []
    && (new ReflectionClass(DumpCompletionCommand::class))->isFinal()
    && $shells->isInitialized(new DumpCompletionCommand());
