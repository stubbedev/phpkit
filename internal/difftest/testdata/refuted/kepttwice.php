<?php

use Symfony\Component\Console\Descriptor\JsonDescriptor;
use Symfony\Component\Console\Descriptor\MarkdownDescriptor;
use Symfony\Component\Console\Descriptor\ReStructuredTextDescriptor;
use Symfony\Component\Console\Descriptor\TextDescriptor;
use Symfony\Component\Console\Descriptor\XmlDescriptor;
use Symfony\Component\Console\Input\InputDefinition;
use Symfony\Component\Console\Input\InputOption;
use Symfony\Component\Console\Output\BufferedOutput;
use Symfony\Component\CssSelector\CssSelectorConverter;
use Symfony\Component\Routing\Matcher\TraceableUrlMatcher;
use Symfony\Component\Routing\Matcher\UrlMatcher;
use Symfony\Component\Routing\RequestContext;
use Symfony\Component\Routing\Route;
use Symfony\Component\Routing\RouteCollection;

$strict = static function (int $level, string $message): never {
    throw new \ErrorException($message, 0, $level);
};
set_error_handler($strict);

try {
    foreach ([null, 'o', 'o|p'] as $shortcut) {
        $option = new InputOption('option', $shortcut);
        $definition = new InputDefinition([$option]);
        $definition->getSynopsis();
        foreach ([new JsonDescriptor(), new MarkdownDescriptor(), new ReStructuredTextDescriptor(), new TextDescriptor(), new XmlDescriptor()] as $descriptor) {
            $descriptor->describe(new BufferedOutput(), $option);
        }
    }

    $converter = new CssSelectorConverter();
    $converter->toXPath('svg|rect[svg|width]');
    $converter->toXPath('rect[width]');

    $routes = new RouteCollection();
    $routes->add('hosted', new Route('/a', [], [], [], 'example.org'));
    $routes->add('anywhere', new Route('/b'));
    foreach ([UrlMatcher::class, TraceableUrlMatcher::class] as $class) {
        $matcher = new $class($routes, new RequestContext('', 'GET', 'example.org'));
        if ($matcher->match('/a')['_route'] !== 'hosted' || $matcher->match('/b')['_route'] !== 'anywhere') {
            return false;
        }
    }

    return true;
} finally {
    restore_error_handler();
}
