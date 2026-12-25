<?php

use Symfony\Component\Console\Application;
use Symfony\Component\Console\Command\Command;

$application = new Application();
$listed = [new Command('cache:clear'), (new Command('cache:clean'))->setHidden()];
array_map([$application, method_exists($application, 'addCommand') ? 'addCommand' : 'add'], $listed);

return $application->find('cache:cle') === $listed[0];
