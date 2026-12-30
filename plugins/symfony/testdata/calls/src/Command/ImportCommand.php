<?php

namespace App\Command;

use Symfony\Component\Console\Attribute\AsCommand;
use Symfony\Component\Console\Command\Command;

#[AsCommand(name: 'app:import|app:old-import')]
final class ImportCommand extends Command
{
    protected function configure()
    {
    }

    protected function execute($input, $output): int
    {
        return 0;
    }
}
