const buttonsDelete = document.querySelectorAll(".action-delete")

buttonsDelete.forEach((button) => {
  button.addEventListener("click", async () => {
    const confirmed = confirm("Tem certeza que deseja deletar esta nota?")
    if (!confirmed) return

    const noteId = button.dataset.id

    try {
      const response = await fetch(`/delete/${noteId}`, {
        method: "DELETE",
      })

      if (!response.ok) {
        alert("Erro ao deletar a nota.")
        return
      }

      window.location.href = "/"

    } catch (error) {
      console.error("Erro na requisição:", error)
      alert("Falha de conexão ao tentar deletar a nota.")
    }
  })
})
