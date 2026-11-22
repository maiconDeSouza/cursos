package tasks

type Task struct {
	Title string
	Done  bool
}

func (t Task) StatusText() string {
	if t.Done {
		return "Concluída"
	}
	return "Pendente"
}

var Tasks = []Task{
	{Title: "Configurar ambiente de desenvolvimento", Done: true},
	{Title: "Criar repositório no GitHub", Done: true},
	{Title: "Definir estrutura de pastas do projeto", Done: true},
	{Title: "Implementar conexão com o banco de dados", Done: true},
	{Title: "Criar modelo de usuário", Done: true},
	{Title: "Desenvolver endpoint de cadastro", Done: false},
	{Title: "Adicionar autenticação com JWT", Done: false},
	{Title: "Escrever testes unitários para o login", Done: false},
	{Title: "Configurar variáveis de ambiente", Done: true},
	{Title: "Validar campos de entrada da API", Done: false},
	{Title: "Implementar paginação na listagem", Done: false},
	{Title: "Criar middleware de log de requisições", Done: true},
	{Title: "Corrigir bug no cálculo de desconto", Done: false},
	{Title: "Atualizar documentação no README", Done: false},
	{Title: "Configurar Dockerfile da aplicação", Done: false},
	{Title: "Revisar pull request da equipe", Done: true},
	{Title: "Otimizar consulta SQL de relatórios", Done: false},
	{Title: "Adicionar tratamento de erros padronizado", Done: false},
	{Title: "Realizar deploy no ambiente de homologação", Done: false},
	{Title: "Apresentar sprint review para o cliente", Done: false},
}
