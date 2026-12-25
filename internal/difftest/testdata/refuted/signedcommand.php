<?php

use Illuminate\Concurrency\Console\InvokeSerializedClosureCommand;

$command = new InvokeSerializedClosureCommand();
$name = new ReflectionProperty($command, 'name');
$signature = new ReflectionProperty($command, 'signature');

return $name->getValue($command) === 'invoke-serialized-closure'
    && $command->getName() === 'invoke-serialized-closure'
    && $signature->getDeclaringClass()->getName() === InvokeSerializedClosureCommand::class
    && is_string($signature->getDefaultValue());
