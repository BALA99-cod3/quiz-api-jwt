using Microsoft.AspNetCore.Mvc;
using System.Text;
using System.Text.Json;

namespace QuizWeb.Controllers
{
    public class HomeController : Controller
    {
        private readonly HttpClient _httpClient;

        public HomeController()
        {
            _httpClient = new HttpClient();
        }

        public async Task<IActionResult> Index()
        {
            var response = await _httpClient.GetStringAsync("http://localhost:8080/preguntas");

            var preguntas = JsonSerializer.Deserialize<List<Pregunta>>(response);

            return View(preguntas);
        }

        [HttpPost]
        public async Task<IActionResult> Responder(int pregunta_id, string respuesta, string username)
        {
            var data = new
            {
                username = username,
                pregunta_id = pregunta_id,
                respuesta = respuesta
            };

            var content = new StringContent(
                JsonSerializer.Serialize(data),
                Encoding.UTF8,
                "application/json"
            );

            var response = await _httpClient.PostAsync("http://localhost:8080/responder", content);
            var result = await response.Content.ReadAsStringAsync();

            ViewBag.Resultado = result;

            return View("Resultado");
        }

        public class Pregunta
        {
            public int id { get; set; }
            public string pregunta { get; set; }
            public List<string> opciones { get; set; }
        }
    }
}