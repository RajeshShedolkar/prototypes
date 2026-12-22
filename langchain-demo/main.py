
from dotenv import load_dotenv
from langchain_openai import ChatOpenAI
from langchain_core.prompts import PromptTemplate

load_dotenv()

model = ChatOpenAI(
    model="gpt-4.1-mini",
    temperature=0
)

prompt = PromptTemplate.from_template(
    """
    Explain {topic} in simple words.
    Use {language} language.
    Give one real-world example.
    """
)

formatted_prompt = prompt.format(
    topic="Model Context Protocol",
    language="Plain English"
)

print("Formatted Prompt:")
print(formatted_prompt)

response = model.invoke(formatted_prompt)

print("\nAI Response:")
print(response.content)
