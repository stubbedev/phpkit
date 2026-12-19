<?php
namespace App\Command;

use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Input\InputArgument;
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Input\InputOption;
use Symfony\Component\Console\Output\OutputInterface;

final class DynamicCommand extends Command
{
    private string $argument = 'target';

    protected function configure(): void
    {
        $this->addArgument($this->argument, InputArgument::REQUIRED);
        $this->addOption('mode', null, InputOption::VALUE_REQUIRED);
    }

    protected function execute(InputInterface $input, OutputInterface $output): int
    {
        $target = $input->getArgument('target');
        $mode = $input->getOption('mode');
        return self::SUCCESS;
    }
}
