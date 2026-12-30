<?php

namespace CodeIgniter { class Controller { public function initController(): void {} } abstract class BaseModel {} class Model extends BaseModel { protected $beforeInsert = []; } }
namespace CodeIgniter\Router { interface RouteCollectionInterface { public function get(string $from, $to, ?array $options = null): self; public function resource(string $name, ?array $options = null): self; } }
namespace CodeIgniter\Events { class Events { public static function on($eventName, $callback, $priority = 100) {} public static function trigger($eventName, ...$arguments): bool { return true; } } }
namespace CodeIgniter\Test { trait FeatureTestTrait { public function get(string $path, ?array $params = null): object { return new \stdClass(); } } }
