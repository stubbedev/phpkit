<?php

namespace App;

use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Input\InputArgument;
use Symfony\Component\Console\Input\InputDefinition;
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Input\InputOption;
use Symfony\Component\Console\Output\OutputInterface;
use Symfony\Component\Console\Tester\CommandTester;

final class PagesCommand extends Command
{
    protected function configure(): void
    {
        $this->setName('app:pages')->setDefinition(new InputDefinition([
            new InputArgument('files', InputArgument::REQUIRED | InputArgument::IS_ARRAY),
            new InputOption('depth', 'd', InputOption::VALUE_REQUIRED, '', 2.5),
            new InputOption('dry', null, InputOption::VALUE_NONE),
        ]));
    }

    protected function execute(InputInterface $input, OutputInterface $output): int
    {
        $files = $input->getArgument('files');
        $depth = $input->getOption('depth');
        $dry = $input->getOption('dry');

        return Command::SUCCESS;
    }
}

function pages(): void
{
    $pages = new CommandTester(new PagesCommand());
    $defaults = $pages->execute(['files' => ['a']]);
    $given = $pages->execute(['files' => ['a', 'b'], '--depth' => '7', '--dry' => true]);
}
