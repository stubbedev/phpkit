<?php

declare(strict_types=1);

trait AddsRoutes
{
    public function parent(): ?object
    {
        return $this instanceof CollectionOfRoutes ? $this : ($this instanceof SingleRoute ? $this->parentConfigurator : null);
    }
}

class RoutingOfRoutes
{
    use AddsRoutes;
}

class CollectionOfRoutes
{
    use AddsRoutes;

    public function __construct(private ?self $parentConfigurator = null) {}

    public function outer(): ?self
    {
        return $this->parentConfigurator;
    }
}

class SingleRoute
{
    use AddsRoutes;

    public function __construct(protected ?CollectionOfRoutes $parentConfigurator = null) {}
}

final class SpecialRouting extends RoutingOfRoutes {}

final class SpecialCollection extends CollectionOfRoutes {}

final class SpecialRoute extends SingleRoute {}

$collection = new CollectionOfRoutes();
$special = new SpecialCollection($collection);

return $collection->parent() === $collection
    && $special->parent() === $special
    && $special->outer() === $collection
    && (new RoutingOfRoutes())->parent() === null
    && (new SpecialRouting())->parent() === null
    && (new SingleRoute($collection))->parent() === $collection
    && (new SpecialRoute($collection))->parent() === $collection
    && (new SingleRoute())->parent() === null;
