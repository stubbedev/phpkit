<?php

namespace Drupal\node\Hook;

use Drupal\Core\Hook\Attribute\Hook;

#[Hook('queue_info_alter', 'process')]
class NodeQueue {

  public function process($ignored): void {
  }

}
