<?php

use Symfony\Component\Console\Application;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Input\ArrayInput;
use Symfony\Component\Console\Output\NullOutput;

interface Subscribing
{
    /** @return list<\SIG*> */
    public function subscribed(): array;
}

function first(Subscribing $subscribing): mixed
{
    foreach ($subscribing->subscribed() as $signal) {
        return $signal;
    }

    return null;
}

$command = new class('named') extends Command implements Subscribing {
    public function getSubscribedSignals(): array
    {
        return ['SIGUSR1'];
    }

    public function subscribed(): array
    {
        return $this->getSubscribedSignals();
    }
};
$application = new Application();
$application->setAutoExit(false);
$application->setCatchErrors(false);
$application->add($command);
$refused = false;
try {
    $application->run(new ArrayInput(['command' => 'named']), new NullOutput());
} catch (TypeError $error) {
    $refused = str_contains($error->getMessage(), 'must be of type int, string given');
}

return $refused && first($command) === 'SIGUSR1';
