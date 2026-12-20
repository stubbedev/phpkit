<?php

namespace Drupal\mymod\Usage;

use Drupal\Core\Entity\EntityInterface;

class Controller {

  public function build(): string {
    $greeter = \Drupal::service('mymod.greeter');
    return $greeter->greet('x');
  }

  public static function create(): self {
    $config = \Drupal::service('config.factory');
    return new self();
  }

}

trait Helper {

  public function helper(): void {
    $traitGreeter = \Drupal::service('mymod.greeter');
  }

}

final class HelperUser {

  use Helper;

}

enum Status {

  case On;

  public function label(): string {
    $enumGreeter = \Drupal::service('mymod.greeter');
    return $enumGreeter->greet('x');
  }

}

abstract class Labelled implements EntityInterface {

  public function describe(): void {
    $entityGreeter = \Drupal::service('mymod.greeter');
  }

}

function procedural(): void {
  $functionGreeter = \Drupal::service('mymod.greeter');
}
