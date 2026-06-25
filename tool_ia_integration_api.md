{
  "name": "get_delivery_status",
  "description": "Busca o status de entrega e localização do entregador em tempo real.",
  "parameters": {
    "type": "object",
    "properties": {
      "order_id": {
        "type": "string",
        "description": "O número de identificação único do pedido do cliente."
      }
    },
    "required": ["order_id"]
  }
}