<?php

namespace App;

use Laminas\ServiceManager\Factory\FactoryInterface;
use Laminas\Stdlib\AbstractOptions;
use Psr\Container\ContainerInterface;

final class Mailer
{
    public function send(string $to): bool
    {
        return $to !== '';
    }
}

final class Clock
{
}

final class Report
{
}

final class ClockFactory implements FactoryInterface
{
    public function __invoke(ContainerInterface $container, string $requestedName, ?array $options = null): Clock
    {
        return new Clock();
    }
}

final class Options extends AbstractOptions
{
    protected string $fromName = 'a';
    protected ?int $port = null;

    public function getFromName(): string
    {
        return $this->fromName;
    }

    public function setFromName(string $fromName): void
    {
        $this->fromName = $fromName;
    }

    public function getPort(): ?int
    {
        return $this->port;
    }

    public function setPort(?int $port): void
    {
        $this->port = $port;
    }
}

function services(): void
{
    $manager = \manager();
    $mailer = $manager->get(Mailer::class);
    $alias = $manager->get('mail');
    $hops = $manager->get('post');
    $clock = $manager->get('clock');
    $report = $manager->get('report');
    $built = $manager->build('clock');
    $has = $manager->has('mail');
    $hasNot = $manager->has('absent');
}

function options(string $name, int $port): void
{
    $options = new Options(['from_name' => $name]);
    $from = $options->from_name;
    $none = $options->port;
    $options->port = $port;
    $given = $options->port;
    $isset = isset($options->port);
    $all = $options->toArray();
}
