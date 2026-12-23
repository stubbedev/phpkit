<?php

namespace App;

use Symfony\Component\Console\Application;
use Symfony\Component\Console\Command\Command;
use Symfony\Component\Console\Input\InputArgument;
use Symfony\Component\Console\Input\InputInterface;
use Symfony\Component\Console\Input\InputOption;
use Symfony\Component\Console\Output\OutputInterface;
use Symfony\Component\Console\Tester\CommandTester;

final class ReportCommand extends Command
{
    protected function configure(): void
    {
        $this->setName('app:report');
        $this->addArgument('name', InputArgument::REQUIRED);
        $this->addArgument('format', InputArgument::OPTIONAL);
        $this->addArgument('size', InputArgument::OPTIONAL, '', 'a4');
        $this->addArgument('tags', InputArgument::IS_ARRAY);
        $this->addOption('force', 'f', InputOption::VALUE_NONE);
        $this->addOption('limit', 'l', InputOption::VALUE_REQUIRED);
        $this->addOption('page', null, InputOption::VALUE_REQUIRED, '', 1);
        $this->addOption('mail', null, InputOption::VALUE_OPTIONAL);
        $this->addOption('mode', null, InputOption::VALUE_OPTIONAL, '', 'fast');
        $this->addOption('only', null, InputOption::VALUE_REQUIRED | InputOption::VALUE_IS_ARRAY);
        $this->addOption('maybe', null, InputOption::VALUE_OPTIONAL | InputOption::VALUE_IS_ARRAY);
        $this->addOption('color', null, InputOption::VALUE_NEGATABLE);
        $this->addOption('cache', null, InputOption::VALUE_NEGATABLE, '', true);
    }

    protected function initialize(InputInterface $input, OutputInterface $output): void
    {
        $early = $input->getArgument('name');
        $earlySize = $input->getArgument('size');
    }

    protected function execute(InputInterface $input, OutputInterface $output): int
    {
        $name = $input->getArgument('name');
        $format = $input->getArgument('format');
        $size = $input->getArgument('size');
        $tags = $input->getArgument('tags');
        $force = $input->getOption('force');
        $limit = $input->getOption('limit');
        $page = $input->getOption('page');
        $mail = $input->getOption('mail');
        $mode = $input->getOption('mode');
        $only = $input->getOption('only');
        $maybe = $input->getOption('maybe');
        $color = $input->getOption('color');
        $cache = $input->getOption('cache');
        $verbose = $input->getOption('verbose');
        $quiet = $input->getOption('quiet');

        return Command::SUCCESS;
    }
}

function reports(string $name): void
{
    $report = new CommandTester((new Application())->addCommand(new ReportCommand()) ?? new ReportCommand());
    $plain = $report->execute(['name' => $name]);
    $full = $report->execute([
        'name' => $name, 'format' => 'pdf', 'size' => 'a5', 'tags' => ['a', 'b'], '--force' => true, '--limit' => '3', '--page' => '2',
        '--mail' => 'x', '--mode' => 'slow', '--only' => ['x', 'y'], '--maybe' => ['z'], '--color' => true, '--no-cache' => true,
    ]);
    $bare = $report->execute(['name' => $name, '--mail' => null, '--mode' => null, '--maybe' => [null], '--no-color' => true]);
}
