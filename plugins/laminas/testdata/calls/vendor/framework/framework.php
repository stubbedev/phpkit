<?php

namespace Laminas\Mvc\Controller { abstract class AbstractController {} abstract class AbstractActionController extends AbstractController {} }
namespace Laminas\EventManager { interface EventManagerInterface { public function attach($eventName, callable $listener, $priority = 1); public function trigger($eventName, $target = null, $argv = []); } }
namespace Laminas\ServiceManager\Factory { interface FactoryInterface { public function __invoke($container, $requestedName, ?array $options = null); } }
namespace Psr\Http\Server { interface RequestHandlerInterface { public function handle($request); } }
namespace Mezzio { class Application { public function get(string $path, $middleware, ?string $name = null) {} } }
