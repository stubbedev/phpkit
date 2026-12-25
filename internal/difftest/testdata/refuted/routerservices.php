<?php

use Symfony\Component\Config\Loader\LoaderInterface;
use Symfony\Component\Config\Loader\LoaderResolverInterface;
use Symfony\Component\Routing\Generator\UrlGenerator;
use Symfony\Component\Routing\Generator\UrlGeneratorInterface;
use Symfony\Component\Routing\Matcher\RequestMatcherInterface;
use Symfony\Component\Routing\Matcher\UrlMatcher;
use Symfony\Component\Routing\Matcher\UrlMatcherInterface;
use Symfony\Component\Routing\RouteCollection;
use Symfony\Component\Routing\Router;

final class NoRoutes implements LoaderInterface
{
    public function load(mixed $resource, ?string $type = null): mixed
    {
        return new RouteCollection();
    }

    public function supports(mixed $resource, ?string $type = null): bool
    {
        return true;
    }

    public function getResolver(): LoaderResolverInterface
    {
        throw new \LogicException();
    }

    public function setResolver(LoaderResolverInterface $resolver): void {}
}

final class OtherService
{
    public function __construct(mixed ...$arguments) {}
}

$matcher = (new \ReflectionProperty(Router::class, 'matcher'))->getType();
$generator = (new \ReflectionProperty(Router::class, 'generator'))->getType();
$matchers = array_map(strval(...), $matcher->getTypes());
sort($matchers);
if ($matchers !== [RequestMatcherInterface::class, UrlMatcherInterface::class] || (string) $generator !== UrlGeneratorInterface::class) {
    return false;
}

$router = new Router(new NoRoutes(), 'a', ['matcher_class' => UrlMatcher::class, 'generator_class' => UrlGenerator::class]);
if ($router->getMatcher() !== $router->getMatcher() || $router->getGenerator() !== $router->getGenerator()) {
    return false;
}

$refused = 0;
foreach (['getMatcher', 'getGenerator'] as $service) {
    try {
        (new Router(new NoRoutes(), 'a', ['matcher_class' => OtherService::class, 'generator_class' => OtherService::class]))->$service();
    } catch (\TypeError $error) {
        $refused += (int) str_starts_with($error->getMessage(), 'Cannot assign OtherService to property');
    }
}

return $refused === 2;
