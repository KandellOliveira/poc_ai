pythonimport requests

# 1. Sua função real que bate na API do iFood (Simulação)
def get_delivery_status(order_id):
    # Na vida real, você usaria requests.get(f"https://ifood.com{order_id}")
    # Simulando o retorno da API:
    return {
        "status": "A CAMINHO",
        "entregador_nome": "Carlos Silva",
        "veiculo": "Moto Honda Fan preta",
        "tempo_estimado_minutos": 7,
        "distancia_km": 1.8
      }

# 2. O fluxo de execução do Chatbot
def processar_chat_com_rag_e_api(mensagem_cliente, pedido_atual_id):
    # Passo A: Envia a pergunta do cliente e a definição da ferramenta para a IA
    # A IA vai analisar e responder: "Preciso rodar a função get_delivery_status para o pedido X"
    
    # Passo B: Seu código executa a função localmente com o ID do pedido
    dados_api = get_delivery_status(pedido_atual_id)
    
    # Passo C: O RAG entra em ação para buscar as políticas (ex: tolerância de atraso)
    contexto_rag = "Política: O prazo de entrega é uma estimativa. Se atrasar mais de 30 minutos, o cliente pode cancelar."
    
    # Passo D: Envia TUDO de volta para a IA (Pergunta + Dados da API + Contexto do RAG)
    prompt_final = f"""
    Contexto da Empresa: {contexto_rag}
    Dados em Tempo Real do Pedido: {dados_api}
    Pergunta do Cliente: {mensagem_cliente}
    
    Gere uma resposta atualizada e empática baseada nesses dados.
    """
    
    # O modelo gera a resposta final para o usuário
    return prompt_final