# design-patterns


# SOLID Design Principles

1 - Single Responsibility Principle (SRP)
2 - Open-Closed Principle (OCP)
3 - Liskov Substitution Principle (LSP)
4 - Interface Segregation Principle (ISP)
5 - Dependency Inversion Principle (DIP)


1 - Single Responsibility Principle (SRP)

O que é o SRP? É o princípio de que uma struct ou função deve ter apenas uma única razão para mudar.

Como aplicamos isso? Quebrando grandes funções ou structs que fazem várias coisas em partes menores, cada uma com uma responsabilidade bem definida.

Qual a principal ferramenta em Go para isso? As interfaces, pois elas nos permitem separar a intenção (o que precisa ser feito, como WritePedido()) da implementação (como a ação é feita, como DBWriter).

Código exemplo example-interface.go

2 - Open-Closed Principle (OCP)

O que é o OCP? É o princípio de que o código deve ser aberto para extensão, mas fechado para modificação.

Como aplicamos isso? Usando interfaces. Elas permitem que você adicione novas funcionalidades (como salvar em JSON) criando novas structs que implementam a mesma interface.

Qual a grande vantagem? Você pode estender seu sistema sem alterar o código existente, o que reduz o risco de introduzir novos bugs e torna o código mais fácil de manter.

3 - Liskov Substitution Principle (LSP)

O que é o LSP? Um objeto de um tipo que implementa uma interface deve ser capaz de substituir outro tipo que também implementa a mesma interface, sem causar comportamentos inesperados.

Como aplicamos isso? Garantindo que as nossas implementações de interfaces honrem o contrato de comportamento implícito na interface. Se a interface Notificador implica em enviar a mensagem, todas as implementações devem enviar a mensagem, mesmo que o meio seja diferente (e-mail, SMS, etc.). Se não podem, talvez a interface não esteja bem definida.

A grande vantagem: Código mais previsível e robusto. Você pode ter certeza de que, ao passar uma struct para uma função que espera uma interface, o comportamento será o que você espera, independentemente da implementação.


4 - Interface Segregation Principle (ISP)

O que é o ISP? Clientes (suas structs ou funções) não devem ser forçados a depender de interfaces que eles não usam. É melhor ter muitas interfaces pequenas e específicas do que uma única interface grande e "gorda". 

Como aplicamos isso? Segregando interfaces. Se uma interface tem muitos métodos, nós a dividimos em interfaces menores e mais focadas, cada uma com sua própria responsabilidade. Por exemplo, em vez de uma única interface Pedido, podemos ter PedidoWriter, PedidoCacher e Notificador. 

Qual a grande vantagem? Maior flexibilidade e código mais fácil de manter e testar. structs só precisam implementar as interfaces que realmente precisam, o que evita dependências desnecessárias e deixa o design mais limpo e coeso.


5 - Dependency Inversion Principle (DIP)

O que é o DIP?
O princípio da inversão de dependência. Módulos de alto nível e de baixo nível devem depender de abstrações (interfaces), e não de implementações concretas. Isso "inverte" o fluxo de dependência no seu código.

Como aplicamos isso em Go?
Usando interfaces para desacoplar as responsabilidades. Em vez de uma função receber um tipo concreto (DBWriter), ela recebe uma interface (PedidoWriter). A implementação concreta (DBWriter) implementa essa interface.

Qual a grande vantagem?
Acoplamento baixo. Seu código se torna extremamente flexível, pois você pode facilmente substituir implementações (como trocar de um banco de dados para um arquivo JSON) sem modificar o código de alto nível. Isso torna o sistema mais robusto e fácil de manter, de testar e de evoluir.