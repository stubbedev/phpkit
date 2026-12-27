<?php

$routes = new \Symfony\Component\Routing\RouteCollection();
$routes->add('secure', new \Symfony\Component\Routing\Route('/a/', schemes: ['https']));
$matcher = new class($routes, new \Symfony\Component\Routing\RequestContext()) extends \Symfony\Component\Routing\Matcher\RedirectableUrlMatcher {
    /** @var list<array{list<string>, list<string>}> */
    public array $left = [];

    protected function matchCollection(string $pathinfo, \Symfony\Component\Routing\RouteCollection $routes): array
    {
        $matched = parent::matchCollection($pathinfo, $routes);
        $this->left[] = [$matched, $this->allowSchemes, $this->trailingSlashSchemes];

        return $matched;
    }

    public function redirect(string $path, string $route, ?string $scheme = null): array
    {
        return ['path' => $path, 'scheme' => $scheme];
    }
};
$redirected = $matcher->match('/a');

return $matcher->left[1] === [[], ['https'], []] && $redirected['path'] === '/a/' && $redirected['scheme'] === 'https';
