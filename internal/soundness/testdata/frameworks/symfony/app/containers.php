<?php

namespace App;

use Symfony\Component\Config\FileLocator;
use Symfony\Component\DependencyInjection\ContainerBuilder;
use Symfony\Component\DependencyInjection\ContainerInterface;
use Symfony\Component\DependencyInjection\Loader\YamlFileLoader;

function container(): ContainerBuilder
{
    $container = new ContainerBuilder();
    (new YamlFileLoader($container, new FileLocator(dirname((string) (new \ReflectionClass(ContainerBuilder::class))->getFileName()))))->load(\CONFIG . '/services.yaml');
    $container->compile();

    return $container;
}

function services(): void
{
    $container = container();
    $mailer = $container->get(Mailer::class);
    $alias = $container->get('app.mailer');
    $clock = $container->get(Clock::class);
    $optional = $container->get('absent', ContainerInterface::NULL_ON_INVALID_REFERENCE);
    $has = $container->has(Mailer::class);
    $hasNot = $container->has('absent');
}

function parameters(): void
{
    $container = container();
    $name = $container->getParameter('app.name');
    $limit = $container->getParameter('app.limit');
    $ratio = $container->getParameter('app.ratio');
    $debug = $container->getParameter('app.debug');
    $nothing = $container->getParameter('app.nothing');
    $locales = $container->getParameter('app.locales');
    $mail = $container->getParameter('app.mail');
    $has = $container->hasParameter('app.name');
    $hasNot = $container->hasParameter('app.absent');
    $bag = $container->getParameterBag();
    $bagName = $bag->get('app.name');
    $bagHas = $bag->has('app.limit');
}
