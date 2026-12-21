
from dotenv import load_dotenv
from langchain_openai import ChatOpenAI

load_dotenv()

model = ChatOpenAI(
    model="gpt-4.1-mini",
    temperature=0
)

response = model.invoke(
    "Explain MCP(Model Context Protocol) in simple words with a real-world example, in 3-4 lines"
)

print(response.content)
