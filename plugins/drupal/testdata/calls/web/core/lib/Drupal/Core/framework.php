<?php

namespace Drupal\Core\Hook\Attribute { #[\Attribute] class Hook { public function __construct(public string $hook, public string $method = '', public ?string $module = null) {} } }
namespace Drupal\Core\Extension { interface ModuleHandlerInterface { public function invokeAll($hook, array $args = []); public function alter($type, &$data, &$context1 = null, &$context2 = null); } }
namespace Drupal\Core\Form { interface FormInterface { public function buildForm(array $form, $form_state); public function submitForm(array &$form, $form_state); } }
