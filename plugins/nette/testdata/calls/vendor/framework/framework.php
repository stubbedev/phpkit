<?php

namespace Nette { trait SmartObject { public function __get(string $name): mixed { return null; } } }
namespace Nette\ComponentModel { abstract class Container {} }
namespace Nette\Application\UI { abstract class Component extends \Nette\ComponentModel\Container {} abstract class Control extends Component {} abstract class Presenter extends Control {} class Form extends \Nette\ComponentModel\Container { /** @var array<callable> */ public $onSuccess = []; } }
