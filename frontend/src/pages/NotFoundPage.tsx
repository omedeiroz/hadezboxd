import { Link } from 'react-router'
import { useDocumentTitle } from '../hooks'

export function NotFoundPage() {
  useDocumentTitle('Página não encontrada')
  return (
    <div className="container narrow not-found">
      <h1>Desculpe, não encontramos essa página.</h1>
      <p>
        Talvez o link esteja errado. <Link to="/">Voltar para o início</Link>.
      </p>
    </div>
  )
}
